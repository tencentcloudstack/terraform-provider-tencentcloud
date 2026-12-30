package alb

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &AlbLoadBalancerResource{}
	_ resource.ResourceWithImportState = &AlbLoadBalancerResource{}
	_ resource.ResourceWithModifyPlan  = &AlbLoadBalancerResource{}
)

// defaultAlbLoadBalancerAsyncTimeout is the built-in maximum duration to wait
// for an asynchronous load balancer task when the user does not override it
// through the `timeouts` block, e.g. `timeouts { create = "20m" }`.
const defaultAlbLoadBalancerAsyncTimeout = 15 * time.Minute

// albLoadBalancerProtectionClearReason accompanies an explicit protection
// disable issued when the user REMOVES the protection block from the
// configuration. The APIs require a 1~255 character reason for a write, and
// an empty reason is rejected by the cloud, so the disable carries this
// placeholder (the previous cloud reason cannot be kept: the request would
// then read as a no-op change for the API). The reason must not contain
// spaces: the cloud rejects them (verified on the real cloud).
const albLoadBalancerProtectionClearReason = "cleared-by-terraform"

// NewAlbLoadBalancerResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbLoadBalancerResource() resource.Resource {
	return &AlbLoadBalancerResource{}
}

// AlbLoadBalancerResource implements resource.Resource for
// tencentcloud_alb_load_balancer.
//
// Every application load balancer write API (create / attributes / address
// type / modification protection / security groups / delete) is asynchronous
// and returns no task id, so each write is followed by an instance status poll
// through DescribeLoadBalancerDetail.
type AlbLoadBalancerResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// AlbLoadBalancerZoneMappingModel maps one element of the zone_mappings set.
type AlbLoadBalancerZoneMappingModel struct {
	SubnetId types.String `tfsdk:"subnet_id"`
	ZoneId   types.String `tfsdk:"zone_id"`
}

// AlbLoadBalancerTagModel maps one element of the tags set.
type AlbLoadBalancerTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// AlbLoadBalancerBillingConfigModel maps the load_balancer_billing_config
// object.
type AlbLoadBalancerBillingConfigModel struct {
	ChargeType         types.String `tfsdk:"charge_type"`
	BandwidthPackageId types.String `tfsdk:"bandwidth_package_id"`
}

// AlbLoadBalancerDeletionProtectionModel maps the deletion_protection object.
type AlbLoadBalancerDeletionProtectionModel struct {
	DeletionProtectionEnabled types.Bool   `tfsdk:"deletion_protection_enabled"`
	Reason                    types.String `tfsdk:"reason"`
}

// AlbLoadBalancerModificationProtectionModel maps the modification_protection
// object.
type AlbLoadBalancerModificationProtectionModel struct {
	ModificationProtectionEnabled types.Bool   `tfsdk:"modification_protection_enabled"`
	OperatorUin                   types.String `tfsdk:"operator_uin"`
	Reason                        types.String `tfsdk:"reason"`
}

// AlbLoadBalancerResourceModel maps the schema attributes; each attribute
// appears exactly once.
type AlbLoadBalancerResourceModel struct {
	Id                        types.String           `tfsdk:"id"`
	Timeouts                  resourcetimeouts.Value `tfsdk:"timeouts"`
	AddressType               types.String           `tfsdk:"address_type"`
	LoadBalancerBillingConfig types.Object           `tfsdk:"load_balancer_billing_config"`
	VpcId                     types.String           `tfsdk:"vpc_id"`
	ZoneMappings              types.Set              `tfsdk:"zone_mappings"`
	AddressIpVersion          types.String           `tfsdk:"address_ip_version"`
	DeletionProtection        types.Object           `tfsdk:"deletion_protection"`
	InternetAddressType       types.String           `tfsdk:"internet_address_type"`
	LoadBalancerName          types.String           `tfsdk:"load_balancer_name"`
	Tags                      types.Set              `tfsdk:"tags"`
	ModificationProtection    types.Object           `tfsdk:"modification_protection"`
	SecurityGroupIds          types.List             `tfsdk:"security_group_ids"`
}

func (r *AlbLoadBalancerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_load_balancer"
}

// ModifyPlan restores the prior state value of
// load_balancer_billing_config.bandwidth_package_id when the configuration
// omits it.
//
// bandwidth_package_id is Optional+Computed: the cloud answers the bound
// package id on every describe (out-of-band bindings, in particular through
// tencentcloud_alb_load_balancer_bandwidth_package_attachment, are recorded in
// state by Read). The framework marks a Computed attribute whose configuration
// value is null as unknown whenever the proposed plan differs from the prior
// state (MarkComputedNilsAsUnknown), which would show a permanent
// `(known after apply)` diff for an attribute the user never wrote. Restoring
// the prior state value keeps the plan converged; a configured value still
// produces a real diff (and RequiresReplaceIfConfigured turns it into a
// replacement).
func (r *AlbLoadBalancerResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Create (no prior state) and destroy (null plan): nothing to restore.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var config AlbLoadBalancerResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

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

	plan.LoadBalancerBillingConfig = albLoadBalancerKeepPriorBandwidthPackageId(
		ctx,
		plan.LoadBalancerBillingConfig,
		state.LoadBalancerBillingConfig,
		config.LoadBalancerBillingConfig,
		&resp.Diagnostics,
	)
	if resp.Diagnostics.HasError() {
		return
	}

	// Surface protection-block removals as a real plan change. Both blocks
	// are Optional+Computed with UseStateForUnknown: when the user REMOVES
	// a block the plan would otherwise carry the prior state value and show
	// no diff at all, while Update turns the removal into an explicit
	// disable (the cloud keeps the protection otherwise - verified on the
	// real cloud). Planning enabled=false here makes the intent visible;
	// the operator_uin/reason leaves follow the disable semantics (reason
	// gets the placeholder Update will send, operator_uin is cleared by the
	// cloud on disable).
	plan.DeletionProtection = albLoadBalancerPlanRemovalDisableDeletion(
		ctx, config.DeletionProtection, plan.DeletionProtection, state.DeletionProtection, &resp.Diagnostics,
	)
	plan.ModificationProtection = albLoadBalancerPlanRemovalDisableModification(
		ctx, config.ModificationProtection, plan.ModificationProtection, state.ModificationProtection, &resp.Diagnostics,
	)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

// albLoadBalancerKeepPriorBandwidthPackageId restores the prior state value of
// load_balancer_billing_config.bandwidth_package_id when the configuration
// omits it and the framework planned it unknown (see ModifyPlan). A configured
// or unknown configuration value and a null/unknown prior state are left
// untouched, so a real configuration change still diffs (and replaces).
func albLoadBalancerKeepPriorBandwidthPackageId(ctx context.Context, planVal, stateVal, configVal types.Object, diags *diag.Diagnostics) types.Object {
	if planVal.IsNull() || planVal.IsUnknown() {
		return planVal
	}

	if configVal.IsNull() || configVal.IsUnknown() {
		return planVal
	}

	if stateVal.IsNull() || stateVal.IsUnknown() {
		return planVal
	}

	var configModel AlbLoadBalancerBillingConfigModel
	diags.Append(configVal.As(ctx, &configModel, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return planVal
	}

	if !configModel.BandwidthPackageId.IsNull() {
		return planVal
	}

	var planModel AlbLoadBalancerBillingConfigModel
	diags.Append(planVal.As(ctx, &planModel, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return planVal
	}

	if !planModel.BandwidthPackageId.IsUnknown() {
		return planVal
	}

	var stateModel AlbLoadBalancerBillingConfigModel
	diags.Append(stateVal.As(ctx, &stateModel, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return planVal
	}

	if stateModel.BandwidthPackageId.IsUnknown() {
		return planVal
	}

	value, d := types.ObjectValue(albLoadBalancerBillingConfigAttrTypes(), map[string]attr.Value{
		"charge_type":          planModel.ChargeType,
		"bandwidth_package_id": stateModel.BandwidthPackageId,
	})
	diags.Append(d...)
	if d.HasError() {
		return planVal
	}

	return value
}

func (r *AlbLoadBalancerResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an application load balancer instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the load balancer instance, in the format of alb- followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"address_type": schema.StringAttribute{
				Required:    true,
				Description: "Address type of the application load balancer. Valid values: `Internet` (the load balancer has a public IP address and the DNS domain name resolves to the public IP, so it can be accessed from the public network) and `Intranet` (the load balancer only has a private IP address and the DNS domain name resolves to the private IP, so it can only be accessed from the internal network of the VPC where the load balancer resides). Changed in place through ModifyLoadBalancerAddressType.",
			},
			"load_balancer_billing_config": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Billing configuration of the application load balancer instance.",
				Attributes: map[string]schema.Attribute{
					"charge_type": schema.StringAttribute{
						Required:    true,
						Description: "Billing type of the instance. Valid value: `POSTPAID_BY_HOUR` (pay as you go). Note: this field may return null, indicating that no valid value can be obtained.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
						},
					},
					// The cloud answers the bound package id on every describe, so
					// this attribute is Optional+Computed: a configuration that
					// omits it keeps the cloud value instead of planning a diff
					// back to null (which, combined with a replacement modifier on
					// the whole object, replaced the instance on every plan once a
					// bandwidth package was attached out of band, e.g. through
					// tencentcloud_alb_load_balancer_bandwidth_package_attachment).
					// A configured change still replaces the instance.
					"bandwidth_package_id": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "ID of the bandwidth package. The cloud answers the bound package id, so the attribute is Optional+Computed: a configuration that omits it keeps the cloud value instead of planning a diff back to null. A configured change forces recreation.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplaceIfConfigured(),
						},
					},
				},
			},
			"vpc_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the private network. Changing it forces recreation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"zone_mappings": schema.SetNestedAttribute{
				Required:    true,
				Description: "List of availability zone and private network subnet mappings. Up to 10 availability zones are supported. If the current region supports 2 or more availability zones, at least 2 availability zones must be added. No API can change the availability zones of an existing instance, so changing this attribute forces recreation.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"subnet_id": schema.StringAttribute{
							Required:    true,
							Description: "ID of the subnet. Note: this field may return null, indicating that no valid value can be obtained.",
						},
						"zone_id": schema.StringAttribute{
							Required:    true,
							Description: "ID of the availability zone. Up to 10 availability zones are supported. If the current region supports 2 or more availability zones, at least 2 availability zones must be added. The information of an availability zone ID can be obtained through the DescribeZones API. Note: this field may return null, indicating that no valid value can be obtained.",
						},
					},
				},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			"address_ip_version": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "IP address version. Valid values: `IPv4` and `IPv6`. Changing it forces recreation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"deletion_protection": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Deletion protection configuration.",
				Attributes: map[string]schema.Attribute{
					"deletion_protection_enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether to enable deletion protection. Once enabled, the instance is protected from accidental deletion. `true`: enable deletion protection; `false`: disable deletion protection.",
					},
					"reason": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Reason description for enabling deletion protection. Length: 1~255 characters. It must be composed of Chinese and harmless strings, and may contain Chinese characters, letters, digits, hyphens (-), slashes (/), periods (.) and underscores (_).",
						Validators: []validator.String{
							albLoadBalancerNonEmptyReasonValidator{},
						},
					},
				},
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
			},
			"internet_address_type": schema.StringAttribute{
				Optional:    true,
				Description: "EIP address type. Valid values: `EIP` (regular elastic public IP), `AntiDDoSEIP` (Anti-DDoS EIP), `AnycastEIP` (accelerated EIP), `HighQualityEIP` (premium IP, only supported in Singapore and Chinese Hong Kong) and `ResidentialEIP` (native IP). It defaults to `EIP` when not passed. Changing it forces recreation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"load_balancer_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Name of the application load balancer instance. Length: 1~80 characters. It may contain Chinese characters, letters, digits, hyphens (-), slashes (/), periods (.) and underscores (_). Changed in place through ModifyLoadBalancerAttributes.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Tags. Changing them forces recreation.",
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
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			"modification_protection": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Modification protection settings. Changed in place through ModifyLoadBalancerModificationProtection.",
				Attributes: map[string]schema.Attribute{
					"modification_protection_enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether to enable modification protection. Once enabled, the instance is protected from accidental modification or deletion. `true`: enable modification protection; `false`: disable modification protection.",
					},
					"operator_uin": schema.StringAttribute{
						Computed:    true,
						Description: "UIN of the operator that enabled the modification protection.",
					},
					"reason": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Reason description for enabling modification protection. Length: 1~255 characters. It must be composed of Chinese and harmless strings, and may contain Chinese characters, letters, digits, hyphens (-), slashes (/), periods (.) and underscores (_).",
						Validators: []validator.String{
							albLoadBalancerNonEmptyReasonValidator{},
						},
					},
				},
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
			},
			"security_group_ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "IDs of the security groups bound to the application load balancer instance. The order is significant: security groups are matched from top to bottom by priority, so this is an ordered list. Changed in place through SetLoadBalancerSecurityGroups.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": albLoadBalancerTimeoutsBlock(ctx),
		},
	}
}

// albLoadBalancerTimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module. Every load balancer write API is
// asynchronous, so the create, update and delete stages are all configurable.
func albLoadBalancerTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Update:            true,
		Delete:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous creation task. Default is `15m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous update task. Default is `15m`.",
		DeleteDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous deletion task. Default is `15m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/update/delete operations."
		return nested
	}

	return block
}

// Create handles `terraform apply` for new resources.
func (r *AlbLoadBalancerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbLoadBalancerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultAlbLoadBalancerAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	createLoadBalancerRequest := albv20251030.NewCreateLoadBalancerRequest()
	createLoadBalancerRequest.AddressType = plan.AddressType.ValueStringPointer()
	createLoadBalancerRequest.LoadBalancerBillingConfig = expandAlbLoadBalancerBillingConfig(ctx, plan.LoadBalancerBillingConfig, &resp.Diagnostics)
	createLoadBalancerRequest.VpcId = plan.VpcId.ValueStringPointer()
	createLoadBalancerRequest.ZoneMappings = expandAlbLoadBalancerZoneMappings(ctx, plan.ZoneMappings, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if !plan.AddressIpVersion.IsNull() && !plan.AddressIpVersion.IsUnknown() {
		createLoadBalancerRequest.AddressIpVersion = plan.AddressIpVersion.ValueStringPointer()
	}

	if !plan.InternetAddressType.IsNull() && !plan.InternetAddressType.IsUnknown() {
		createLoadBalancerRequest.InternetAddressType = plan.InternetAddressType.ValueStringPointer()
	}

	if !plan.LoadBalancerName.IsNull() && !plan.LoadBalancerName.IsUnknown() {
		createLoadBalancerRequest.LoadBalancerName = plan.LoadBalancerName.ValueStringPointer()
	}

	if !plan.DeletionProtection.IsNull() && !plan.DeletionProtection.IsUnknown() {
		createLoadBalancerRequest.DeleteProtection = expandAlbLoadBalancerDeletionProtection(ctx, plan.DeletionProtection, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	createLoadBalancerRequest.Tags = expandAlbLoadBalancerTags(ctx, plan.Tags, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// The idempotency token is generated internally: it is fixed once per
	// apply, so a retried CreateLoadBalancer call inside the retry loop cannot
	// create the same load balancer twice.
	createLoadBalancerRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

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

	// Persist the identity before waiting so a failed or timed-out wait still
	// leaves a destroyable load balancer in state. The persisted copy has its
	// unknown computed values normalized to null (state can never hold an
	// unknown); the plan itself keeps them unknown so the read-back below can
	// adopt the cloud answer for exactly those attributes.
	persisted := plan
	normalizeAlbLoadBalancerComputedUnknowns(&persisted)

	resp.Diagnostics.Append(resp.State.Set(ctx, &persisted)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitLoadBalancerActive(ctx, loadBalancerId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB load balancer creation",
			fmt.Sprintf("load balancer %s creation wait failed: %v", loadBalancerId, err),
		)

		return
	}

	// CreateLoadBalancer carries neither the modification protection nor the
	// security groups, so both are applied right after the instance became
	// active, each through its own dedicated API.
	if !plan.ModificationProtection.IsNull() && !plan.ModificationProtection.IsUnknown() {
		modifyLoadBalancerModificationProtectionRequest := albv20251030.NewModifyLoadBalancerModificationProtectionRequest()
		modifyLoadBalancerModificationProtectionRequest.LoadBalancerId = fwHelper.String(loadBalancerId)

		var protection AlbLoadBalancerModificationProtectionModel
		resp.Diagnostics.Append(plan.ModificationProtection.As(ctx, &protection, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		modifyLoadBalancerModificationProtectionRequest.ModificationProtectionEnabled = fwHelper.BoolPointerFromValue(protection.ModificationProtectionEnabled)
		// The API requires 1~255 characters: an empty reason is not sent so the
		// cloud keeps the current one instead of rejecting the request.
		modifyLoadBalancerModificationProtectionRequest.Reason = albLoadBalancerReasonPointer(protection.Reason)

		if err := service.ModifyLoadBalancerModificationProtection(ctx, modifyLoadBalancerModificationProtectionRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error enabling ALB load balancer modification protection",
				fmt.Sprintf("ModifyLoadBalancerModificationProtection failed: %v", err),
			)

			return
		}

		if err := service.WaitLoadBalancerActive(ctx, loadBalancerId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for ALB load balancer modification protection",
				fmt.Sprintf("load balancer %s wait failed: %v", loadBalancerId, err),
			)

			return
		}
	}

	if !plan.SecurityGroupIds.IsNull() && !plan.SecurityGroupIds.IsUnknown() {
		securityGroups := fwHelper.PointersFromList[string](ctx, plan.SecurityGroupIds, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		// An explicitly empty set means "bind nothing": the create API already
		// starts without security groups, and SetLoadBalancerSecurityGroups
		// requires a non-empty list, so the call is skipped instead of sending
		// an invalid request.
		if len(securityGroups) > 0 {
			setLoadBalancerSecurityGroupsRequest := albv20251030.NewSetLoadBalancerSecurityGroupsRequest()
			setLoadBalancerSecurityGroupsRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
			setLoadBalancerSecurityGroupsRequest.SecurityGroups = securityGroups

			if err := service.SetLoadBalancerSecurityGroups(ctx, setLoadBalancerSecurityGroupsRequest); err != nil {
				resp.Diagnostics.AddError(
					"Error setting ALB load balancer security groups",
					fmt.Sprintf("SetLoadBalancerSecurityGroups failed: %v", err),
				)

				return
			}

			if err := service.WaitLoadBalancerActive(ctx, loadBalancerId, timeout); err != nil {
				resp.Diagnostics.AddError(
					"Error waiting for ALB load balancer security groups",
					fmt.Sprintf("load balancer %s wait failed: %v", loadBalancerId, err),
				)
				return
			}
		}
	}

	detail, err := service.DescribeLoadBalancerDetail(ctx, newAlbLoadBalancerDetailRequest(loadBalancerId))
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB load balancer after create", err.Error())
		return
	}

	// The apply read-back keeps every value the plan already knows and only
	// adopts the cloud answer for the attributes that were unknown at plan
	// time, so the persisted state always matches the plan.
	resp.Diagnostics.Append(applyAlbLoadBalancerCloudValues(ctx, &plan, detail)...)
	if resp.Diagnostics.HasError() {
		return
	}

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

	service := NewAlbService(r.Client())

	detail, err := service.DescribeLoadBalancerDetail(ctx, newAlbLoadBalancerDetailRequest(loadBalancerId))
	if err != nil {
		// A confirmed absent load balancer is dropped from state so that
		// Terraform plans a recreation.
		if errors.Is(err, fwHelper.ErrNotFound) {
			resp.Diagnostics.AddWarning(
				"Resource not found",
				fmt.Sprintf("ALB load balancer %s not found, removing from state.", loadBalancerId),
			)

			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Error reading ALB load balancer", err.Error())
		return
	}

	resp.Diagnostics.Append(refreshAlbLoadBalancerModel(ctx, &state, detail)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. Each update API is called only when
// an attribute it is responsible for changed; the read-back always runs.
func (r *AlbLoadBalancerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// The configuration drives the removal semantics below (a removed block
	// means config null while the state holds the prior cloud value). A nil
	// raw config (unit tests and legacy callers that only pass plan/state)
	// has no removal information; `configHasValues=false` then disables the
	// config-driven guards and restores the plain plan-vs-state behavior.
	var config AlbLoadBalancerResourceModel
	configHasValues := false
	if !req.Config.Raw.IsNull() {
		resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
		if resp.Diagnostics.HasError() {
			return
		}
		configHasValues = true
	}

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

	// The modification protection toggle MUST be applied before any other
	// attribute write: while modification protection is ENABLED the cloud
	// rejects ModifyLoadBalancerAttributes with UnsupportedOperation
	// (verified on the real cloud), so disabling it first is the only order
	// that lets a combined "disable modification protection + change other
	// attributes" update succeed.
	//
	// The guard is config-driven, not a bare plan/state Equal: both blocks
	// are Optional+Computed with UseStateForUnknown, so a REMOVED block
	// plans equal to the state (the prior cloud value) and a bare Equal
	// would silently drop the user's removal - the protection would stay
	// enabled on the cloud with no plan diff at all (verified on the real
	// cloud). The semantics below are:
	//
	//   config set (object or explicit enabled)   -> send the planned value
	//   config omitted, state null (never set)    -> no-op
	//   config omitted, state set (block removed) -> disable on the cloud
	// NOTE on the state shape: the cloud ALWAYS reports a
	// modification_protection object (with enabled=false once untouched), so
	// "state non-null" alone does NOT mean the user configured the block.
	// A removal must only fire when the protection is actually ON in the
	// prior state; otherwise every attribute-only update would carry a
	// spurious disable (whose placeholder reason the cloud rejects while
	// the protection is off).
	mpPriorEnabled := albLoadBalancerModificationProtectionEnabled(state.ModificationProtection)
	mpConfigured := configHasValues && !config.ModificationProtection.IsNull()
	mpRemoval := configHasValues && !mpConfigured && mpPriorEnabled
	mpChanged := !plan.ModificationProtection.Equal(state.ModificationProtection)

	dpPriorEnabled := albLoadBalancerDeletionProtectionEnabled(state.DeletionProtection)
	dpConfigured := configHasValues && !config.DeletionProtection.IsNull()
	dpRemoval := configHasValues && !dpConfigured && dpPriorEnabled
	dpChanged := !plan.DeletionProtection.Equal(state.DeletionProtection)
	nameChanged := !plan.LoadBalancerName.Equal(state.LoadBalancerName)
	attributesChanged := nameChanged || dpChanged || dpRemoval

	// Whether the modification protection write TURNS the protection on.
	// While it is enabled the cloud rejects ModifyLoadBalancerAttributes, so
	// a simultaneous deletion-protection removal must go through the
	// attributes API BEFORE the enabling write, otherwise the whole apply
	// deadlocks against the cloud-side ordering constraint.
	mpTurningOn := false
	if mpConfigured && !plan.ModificationProtection.IsNull() && !plan.ModificationProtection.IsUnknown() {
		mpTurningOn = albLoadBalancerModificationProtectionEnabled(plan.ModificationProtection) && !mpPriorEnabled
	}

	// The attributes write runs first when a deletion-protection removal
	// accompanies a modification-protection ENABLING; the modification
	// protection write runs first in every other case (including its own
	// removal, which must clear the lock before attributes can pass).
	runAttributesFirst := dpRemoval && mpTurningOn
	attributesWritten := false

	if runAttributesFirst {
		if err := r.modifyAlbLoadBalancerAttributes(ctx, service, loadBalancerId, plan, dpRemoval, dpConfigured, resp); err != nil {
			return
		}
		attributesWritten = true
	}

	if mpConfigured || mpRemoval || mpChanged {
		timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultAlbLoadBalancerAsyncTimeout)
		resp.Diagnostics.Append(timeoutDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		var modifyLoadBalancerModificationProtectionRequest *albv20251030.ModifyLoadBalancerModificationProtectionRequest
		if mpRemoval || (mpConfigured && plan.ModificationProtection.IsNull()) {
			// The block was removed from the configuration (config null while
			// the state/plan hold the prior cloud value through
			// UseStateForUnknown): explicitly disable the protection, otherwise
			// the removal would be a silent no-op.
			modifyLoadBalancerModificationProtectionRequest = albv20251030.NewModifyLoadBalancerModificationProtectionRequest()
			modifyLoadBalancerModificationProtectionRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
			modifyLoadBalancerModificationProtectionRequest.ModificationProtectionEnabled = fwHelper.Bool(false)
			modifyLoadBalancerModificationProtectionRequest.Reason = fwHelper.String(albLoadBalancerProtectionClearReason)
		} else if !plan.ModificationProtection.IsNull() && !plan.ModificationProtection.IsUnknown() {
			modifyLoadBalancerModificationProtectionRequest = albv20251030.NewModifyLoadBalancerModificationProtectionRequest()
			modifyLoadBalancerModificationProtectionRequest.LoadBalancerId = fwHelper.String(loadBalancerId)

			var protection AlbLoadBalancerModificationProtectionModel
			resp.Diagnostics.Append(plan.ModificationProtection.As(ctx, &protection, basetypes.ObjectAsOptions{})...)
			if resp.Diagnostics.HasError() {
				return
			}

			modifyLoadBalancerModificationProtectionRequest.ModificationProtectionEnabled = fwHelper.BoolPointerFromValue(protection.ModificationProtectionEnabled)
			// The API requires 1~255 characters: an empty reason is not sent so
			// the cloud keeps the current one instead of rejecting the request.
			modifyLoadBalancerModificationProtectionRequest.Reason = albLoadBalancerReasonPointer(protection.Reason)
		}

		if modifyLoadBalancerModificationProtectionRequest != nil {
			if err := service.ModifyLoadBalancerModificationProtection(ctx, modifyLoadBalancerModificationProtectionRequest); err != nil {
				resp.Diagnostics.AddError(
					"Error updating ALB load balancer modification protection",
					fmt.Sprintf("ModifyLoadBalancerModificationProtection failed: %v", err),
				)

				return
			}

			if err := service.WaitLoadBalancerActive(ctx, loadBalancerId, timeout); err != nil {
				resp.Diagnostics.AddError(
					"Error waiting for ALB load balancer modification protection",
					fmt.Sprintf("load balancer %s wait failed: %v", loadBalancerId, err),
				)

				return
			}
		}
	}

	if attributesChanged && !attributesWritten {
		if err := r.modifyAlbLoadBalancerAttributes(ctx, service, loadBalancerId, plan, dpRemoval, dpConfigured, resp); err != nil {
			return
		}
	}

	// Only the network address type is updatable here. ModifyLoadBalancerAddressType
	// takes the zone mappings as an accompanying parameter of that switch, and no
	// ALB API can change the availability zones of an existing instance, so
	// zone_mappings carries RequiresReplace and is not part of this guard.
	addressTypeChanged := !plan.AddressType.Equal(state.AddressType)
	if addressTypeChanged {
		timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultAlbLoadBalancerAsyncTimeout)
		resp.Diagnostics.Append(timeoutDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		modifyLoadBalancerAddressTypeRequest := albv20251030.NewModifyLoadBalancerAddressTypeRequest()
		modifyLoadBalancerAddressTypeRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
		modifyLoadBalancerAddressTypeRequest.AddressType = plan.AddressType.ValueStringPointer()
		// zone_mappings is only sent when it changed through the (replace-only)
		// attribute; a pure address type switch reuses the current state value so
		// the request keeps addressing the same subnets.
		modifyLoadBalancerAddressTypeRequest.ZoneMappings = expandAlbLoadBalancerZoneMappings(ctx, state.ZoneMappings, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		modifyLoadBalancerAddressTypeRequest.BandwidthPackageId = albLoadBalancerBandwidthPackageId(ctx, plan.LoadBalancerBillingConfig, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyLoadBalancerAddressType(ctx, modifyLoadBalancerAddressTypeRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB load balancer address type",
				fmt.Sprintf("ModifyLoadBalancerAddressType failed: %v", err),
			)

			return
		}

		if err := service.WaitLoadBalancerActive(ctx, loadBalancerId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for ALB load balancer address type",
				fmt.Sprintf("load balancer %s wait failed: %v", loadBalancerId, err),
			)

			return
		}
	}

	securityGroupsChanged := !plan.SecurityGroupIds.Equal(state.SecurityGroupIds)
	if securityGroupsChanged {
		timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultAlbLoadBalancerAsyncTimeout)
		resp.Diagnostics.Append(timeoutDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		securityGroups := fwHelper.PointersFromList[string](ctx, plan.SecurityGroupIds, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		// SetLoadBalancerSecurityGroups requires a non-empty SecurityGroups
		// list and the provider omits empty slices from the request body, so
		// "unbind every security group" cannot be expressed through this API.
		// Sending the request anyway would drop `SecurityGroups` entirely and
		// fail (or silently do nothing), so it is reported instead.
		if len(securityGroups) == 0 {
			resp.Diagnostics.AddError(
				"Error updating ALB load balancer security groups",
				"SetLoadBalancerSecurityGroups requires at least one security group id, so `security_group_ids = []` cannot be applied. "+
					"Remove the attribute from the configuration to keep the current groups, or provide a non-empty list.",
			)

			return
		}

		setLoadBalancerSecurityGroupsRequest := albv20251030.NewSetLoadBalancerSecurityGroupsRequest()
		setLoadBalancerSecurityGroupsRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
		setLoadBalancerSecurityGroupsRequest.SecurityGroups = securityGroups

		if err := service.SetLoadBalancerSecurityGroups(ctx, setLoadBalancerSecurityGroupsRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB load balancer security groups",
				fmt.Sprintf("SetLoadBalancerSecurityGroups failed: %v", err),
			)

			return
		}

		if err := service.WaitLoadBalancerActive(ctx, loadBalancerId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for ALB load balancer security groups",
				fmt.Sprintf("load balancer %s wait failed: %v", loadBalancerId, err),
			)

			return
		}
	}

	detail, err := service.DescribeLoadBalancerDetail(ctx, newAlbLoadBalancerDetailRequest(loadBalancerId))
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB load balancer after update", err.Error())
		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(applyAlbLoadBalancerCloudValues(ctx, &plan, detail)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A removal-disable carries a placeholder reason that only exists to
	// satisfy the request; the cloud stores/reset its own values. Refresh
	// the removed blocks from the describe answer so the persisted state
	// matches what a fresh Read would report (otherwise the apply fails
	// with a plan-vs-state inconsistency).
	if dpRemoval {
		plan.DeletionProtection = flattenAlbLoadBalancerDeletionProtection(detail.DeletionProtection, plan.DeletionProtection, &resp.Diagnostics)
	}
	if mpRemoval {
		plan.ModificationProtection = flattenAlbLoadBalancerModificationProtection(detail.ModificationProtection, plan.ModificationProtection, &resp.Diagnostics)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// modifyAlbLoadBalancerAttributes issues the ModifyLoadBalancerAttributes
// write (load balancer name and/or deletion protection) and waits for the
// instance to become active again. Extracted from Update so the deletion
// protection removal can be ordered before or after the modification
// protection write depending on the cloud-side locking constraint:
//
//   - while modification protection is ENABLED the cloud rejects this API
//     (UnsupportedOperation), so its own disable must run first;
//   - while modification protection is being ENABLED the removal must run
//     first, or the disable would hit the just-enabled lock.
func (r *AlbLoadBalancerResource) modifyAlbLoadBalancerAttributes(
	ctx context.Context,
	service AlbService,
	loadBalancerId string,
	plan AlbLoadBalancerResourceModel,
	dpRemoval bool,
	dpConfigured bool,
	resp *resource.UpdateResponse,
) error {
	timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultAlbLoadBalancerAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return fmt.Errorf("timeouts")
	}

	modifyLoadBalancerAttributesRequest := albv20251030.NewModifyLoadBalancerAttributesRequest()
	modifyLoadBalancerAttributesRequest.LoadBalancerId = fwHelper.String(loadBalancerId)
	modifyLoadBalancerAttributesRequest.LoadBalancerName = fwHelper.StringPointerFromValue(plan.LoadBalancerName)
	modifyLoadBalancerAttributesRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

	if dpRemoval || (dpConfigured && plan.DeletionProtection.IsNull()) {
		// The deletion_protection block was removed from the configuration
		// (config null while the state/plan hold the prior cloud value
		// through UseStateForUnknown): explicitly disable the protection,
		// otherwise the removal would be a silent no-op. The API requires
		// 1~255 characters, so a non-empty placeholder reason accompanies
		// the disable.
		modifyLoadBalancerAttributesRequest.DeletionProtection = &albv20251030.DeletionProtectionConfig{
			DeletionProtectionEnabled: fwHelper.Bool(false),
			Reason:                    fwHelper.String(albLoadBalancerProtectionClearReason),
		}
	} else if !plan.DeletionProtection.IsNull() && !plan.DeletionProtection.IsUnknown() {
		modifyLoadBalancerAttributesRequest.DeletionProtection = expandAlbLoadBalancerDeletionProtection(ctx, plan.DeletionProtection, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return fmt.Errorf("deletion protection")
		}
	}

	if err := service.ModifyLoadBalancerAttributes(ctx, modifyLoadBalancerAttributesRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error updating ALB load balancer attributes",
			fmt.Sprintf("ModifyLoadBalancerAttributes failed: %v", err),
		)

		return err
	}

	if err := service.WaitLoadBalancerActive(ctx, loadBalancerId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB load balancer attributes",
			fmt.Sprintf("load balancer %s wait failed: %v", loadBalancerId, err),
		)

		return err
	}

	return nil
}

// Delete handles resource deletion.
func (r *AlbLoadBalancerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbLoadBalancerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	loadBalancerId := state.Id.ValueString()

	timeout, timeoutDiags := state.Timeouts.Delete(ctx, defaultAlbLoadBalancerAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteLoadBalancersRequest := albv20251030.NewDeleteLoadBalancersRequest()
	deleteLoadBalancersRequest.LoadBalancerIds = []*string{fwHelper.String(loadBalancerId)}
	deleteLoadBalancersRequest.ClientToken = fwHelper.String(fwHelper.BuildUUID())

	service := NewAlbService(r.Client())

	if err := service.DeleteLoadBalancers(ctx, deleteLoadBalancersRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting ALB load balancer",
			fmt.Sprintf("DeleteLoadBalancers failed: %v", err),
		)

		return
	}

	if err := service.WaitLoadBalancerDeleted(ctx, loadBalancerId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB load balancer deletion",
			fmt.Sprintf("load balancer %s deletion wait failed: %v", loadBalancerId, err),
		)

		return
	}
}

// newAlbLoadBalancerDetailRequest builds the exact-lookup describe request.
func newAlbLoadBalancerDetailRequest(loadBalancerId string) *albv20251030.DescribeLoadBalancerDetailRequest {
	request := albv20251030.NewDescribeLoadBalancerDetailRequest()
	request.LoadBalancerId = fwHelper.String(loadBalancerId)

	return request
}

// normalizeAlbLoadBalancerAddressType maps the address type reported by
// DescribeLoadBalancerDetail onto the value the write APIs accept.
// DescribeLoadBalancerDetail documents the read-back forms `Internet/Public`
// and `Intranet/Internal` while CreateLoadBalancer and
// ModifyLoadBalancerAddressType only accept `Internet` and `Intranet`, so the
// "/Public" and "/Internal" suffix is stripped before the value is written to
// state. Real drift (public vs private) stays visible.
func normalizeAlbLoadBalancerAddressType(addressType *string) *string {
	if addressType == nil {
		return nil
	}

	value := *addressType
	if index := strings.Index(value, "/"); index >= 0 {
		value = value[:index]
	}

	return &value
}

// applyAlbLoadBalancerCloudValues merges the cloud answer into a model that is
// about to be persisted after an apply. Attributes whose plan value is already
// known keep that value verbatim (the plan-equality invariant of the apply
// read-back); only attributes that were unknown at plan time adopt the cloud
// answer, so no unknown value can leak into the state. Drift is reported by
// Read instead.
func applyAlbLoadBalancerCloudValues(ctx context.Context, m *AlbLoadBalancerResourceModel, detail *albv20251030.LoadBalancerDetail) diag.Diagnostics {
	var diags diag.Diagnostics

	if detail == nil {
		return diags
	}

	if detail.LoadBalancerId != nil && *detail.LoadBalancerId != "" {
		m.Id = types.StringValue(*detail.LoadBalancerId)
	}

	if m.AddressType.IsUnknown() {
		m.AddressType = fwHelper.StringPointerValueOrNull(normalizeAlbLoadBalancerAddressType(detail.AddressType))
	}

	if m.AddressIpVersion.IsUnknown() {
		m.AddressIpVersion = fwHelper.StringPointerValueOrNull(detail.AddressIpVersion)
	}

	if m.LoadBalancerName.IsUnknown() {
		m.LoadBalancerName = fwHelper.StringPointerValueOrNull(detail.LoadBalancerName)
	}

	if m.VpcId.IsUnknown() {
		m.VpcId = fwHelper.StringPointerValueOrNull(detail.VpcId)
	}

	if m.SecurityGroupIds.IsUnknown() {
		m.SecurityGroupIds = fwHelper.ListFromPointers(ctx, types.StringType, detail.SecurityGroupIds, &diags)
	}

	m.LoadBalancerBillingConfig = applyAlbLoadBalancerBillingConfig(ctx, m.LoadBalancerBillingConfig, detail.LoadBalancerBillingConfig, &diags)
	m.DeletionProtection = applyAlbLoadBalancerDeletionProtection(ctx, m.DeletionProtection, detail.DeletionProtection, &diags)
	m.ModificationProtection = applyAlbLoadBalancerModificationProtection(ctx, m.ModificationProtection, detail.ModificationProtection, &diags)

	return diags
}

// refreshAlbLoadBalancerModel copies the cloud-side values into the model
// during a Read refresh. User-configurable attributes keep the previous value
// when the cloud omits them, while the purely computed ones record the
// truthful cloud value.
func refreshAlbLoadBalancerModel(ctx context.Context, m *AlbLoadBalancerResourceModel, detail *albv20251030.LoadBalancerDetail) diag.Diagnostics {
	var diags diag.Diagnostics

	if detail == nil {
		return diags
	}

	if detail.LoadBalancerId != nil && *detail.LoadBalancerId != "" {
		m.Id = types.StringValue(*detail.LoadBalancerId)
	}

	m.AddressType = fwHelper.StringValueOrPrev(normalizeAlbLoadBalancerAddressType(detail.AddressType), m.AddressType)
	m.AddressIpVersion = fwHelper.StringValueOrPrev(detail.AddressIpVersion, m.AddressIpVersion)
	m.LoadBalancerName = fwHelper.StringValueOrPrev(detail.LoadBalancerName, m.LoadBalancerName)
	m.VpcId = fwHelper.StringValueOrPrev(detail.VpcId, m.VpcId)

	m.LoadBalancerBillingConfig = flattenAlbLoadBalancerBillingConfig(detail.LoadBalancerBillingConfig, m.LoadBalancerBillingConfig, &diags)
	m.ZoneMappings = flattenAlbLoadBalancerZoneMappings(ctx, detail.ZoneMappings, m.ZoneMappings, &diags)
	m.Tags = flattenAlbLoadBalancerTags(ctx, detail.Tags, m.Tags, &diags)
	m.SecurityGroupIds = fwHelper.ListFromPointersOrPrev(ctx, types.StringType, detail.SecurityGroupIds, m.SecurityGroupIds, &diags)
	m.DeletionProtection = flattenAlbLoadBalancerDeletionProtection(detail.DeletionProtection, m.DeletionProtection, &diags)
	m.ModificationProtection = flattenAlbLoadBalancerModificationProtection(detail.ModificationProtection, m.ModificationProtection, &diags)

	return diags
}

// normalizeAlbLoadBalancerComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeAlbLoadBalancerComputedUnknowns(m *AlbLoadBalancerResourceModel) {
	m.LoadBalancerBillingConfig = normalizeAlbLoadBalancerBillingConfig(m.LoadBalancerBillingConfig)

	if m.DeletionProtection.IsUnknown() {
		m.DeletionProtection = types.ObjectNull(albLoadBalancerDeletionProtectionAttrTypes())
	}

	if m.ModificationProtection.IsUnknown() {
		m.ModificationProtection = types.ObjectNull(albLoadBalancerModificationProtectionAttrTypes())
	}

	if m.SecurityGroupIds.IsUnknown() {
		m.SecurityGroupIds = types.ListNull(types.StringType)
	}
}

// albLoadBalancerZoneMappingAttrTypes mirrors the element type of
// zone_mappings.
func albLoadBalancerZoneMappingAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"subnet_id": types.StringType,
		"zone_id":   types.StringType,
	}
}

// albLoadBalancerTagAttrTypes mirrors the element type of tags.
func albLoadBalancerTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// albLoadBalancerBillingConfigAttrTypes mirrors the load_balancer_billing_config
// object type.
func albLoadBalancerBillingConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"charge_type":          types.StringType,
		"bandwidth_package_id": types.StringType,
	}
}

// albLoadBalancerDeletionProtectionAttrTypes mirrors the deletion_protection
// object type.
func albLoadBalancerDeletionProtectionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"deletion_protection_enabled": types.BoolType,
		"reason":                      types.StringType,
	}
}

// albLoadBalancerModificationProtectionAttrTypes mirrors the
// modification_protection object type.
func albLoadBalancerModificationProtectionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"modification_protection_enabled": types.BoolType,
		"operator_uin":                    types.StringType,
		"reason":                          types.StringType,
	}
}

// expandAlbLoadBalancerBillingConfig converts the billing configuration model
// into the SDK request object.
func expandAlbLoadBalancerBillingConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.LoadBalancerBillingConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbLoadBalancerBillingConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	billingConfig := &albv20251030.LoadBalancerBillingConfig{}
	if !model.ChargeType.IsNull() && !model.ChargeType.IsUnknown() {
		billingConfig.ChargeType = model.ChargeType.ValueStringPointer()
	}

	if !model.BandwidthPackageId.IsNull() && !model.BandwidthPackageId.IsUnknown() {
		billingConfig.BandwidthPackageId = model.BandwidthPackageId.ValueStringPointer()
	}

	return billingConfig
}

// albLoadBalancerBandwidthPackageId extracts the bandwidth package id from the
// billing configuration model (it addresses the shared bandwidth package the
// address type modification must reuse).
func albLoadBalancerBandwidthPackageId(ctx context.Context, v types.Object, diags *diag.Diagnostics) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbLoadBalancerBillingConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return fwHelper.StringPointerFromValue(model.BandwidthPackageId)
}

// expandAlbLoadBalancerZoneMappings converts the zone mapping set into the SDK
// request list.
func expandAlbLoadBalancerZoneMappings(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*albv20251030.ZoneMappingsItem {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbLoadBalancerZoneMappingModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*albv20251030.ZoneMappingsItem, 0, len(models))
	for _, model := range models {
		item := &albv20251030.ZoneMappingsItem{}
		if !model.SubnetId.IsNull() && !model.SubnetId.IsUnknown() {
			item.SubnetId = model.SubnetId.ValueStringPointer()
		}

		if !model.ZoneId.IsNull() && !model.ZoneId.IsUnknown() {
			item.ZoneId = model.ZoneId.ValueStringPointer()
		}

		items = append(items, item)
	}

	return items
}

// expandAlbLoadBalancerTags converts the tag set into the SDK request list.
func expandAlbLoadBalancerTags(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*albv20251030.TagInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []AlbLoadBalancerTagModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	items := make([]*albv20251030.TagInfo, 0, len(models))
	for _, model := range models {
		item := &albv20251030.TagInfo{}
		if !model.TagKey.IsNull() && !model.TagKey.IsUnknown() {
			item.TagKey = model.TagKey.ValueStringPointer()
		}

		if !model.TagValue.IsNull() && !model.TagValue.IsUnknown() {
			item.TagValue = model.TagValue.ValueStringPointer()
		}

		items = append(items, item)
	}

	return items
}

// expandAlbLoadBalancerDeletionProtection converts the deletion protection
// model into the SDK request object.
func expandAlbLoadBalancerDeletionProtection(ctx context.Context, v types.Object, diags *diag.Diagnostics) *albv20251030.DeletionProtectionConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model AlbLoadBalancerDeletionProtectionModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	deletionProtection := &albv20251030.DeletionProtectionConfig{}
	if !model.DeletionProtectionEnabled.IsNull() && !model.DeletionProtectionEnabled.IsUnknown() {
		deletionProtection.DeletionProtectionEnabled = model.DeletionProtectionEnabled.ValueBoolPointer()
	}

	// The API requires 1~255 characters, so an empty string (what a cleared
	// Optional+Computed attribute resolves to) must not be sent: it would be
	// rejected by the cloud. Leaving the field unset keeps the current reason.
	if !model.Reason.IsNull() && !model.Reason.IsUnknown() && model.Reason.ValueString() != "" {
		deletionProtection.Reason = model.Reason.ValueStringPointer()
	}

	return deletionProtection
}

// applyAlbLoadBalancerBillingConfig merges the cloud billing answer into the
// planned object: a known planned leaf keeps its value verbatim (the
// plan-equality invariant of the apply read-back), while an unknown leaf -
// bandwidth_package_id is Optional+Computed and the configuration may omit it
// - adopts the cloud answer.
func applyAlbLoadBalancerBillingConfig(ctx context.Context, plan types.Object, cloud *albv20251030.LoadBalancerBillingConfig, diags *diag.Diagnostics) types.Object {
	if plan.IsNull() || plan.IsUnknown() || cloud == nil {
		return plan
	}

	var model AlbLoadBalancerBillingConfigModel
	diags.Append(plan.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan
	}

	changed := false

	if model.ChargeType.IsUnknown() {
		model.ChargeType = fwHelper.StringPointerValueOrNull(cloud.ChargeType)
		changed = true
	}

	if model.BandwidthPackageId.IsUnknown() {
		model.BandwidthPackageId = types.StringNull()
		if cloud.BandwidthPackageId != nil && *cloud.BandwidthPackageId != "" {
			model.BandwidthPackageId = types.StringValue(*cloud.BandwidthPackageId)
		}
		changed = true
	}

	if !changed {
		return plan
	}

	value, d := types.ObjectValue(albLoadBalancerBillingConfigAttrTypes(), map[string]attr.Value{
		"charge_type":          model.ChargeType,
		"bandwidth_package_id": model.BandwidthPackageId,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan
	}

	return value
}

// normalizeAlbLoadBalancerBillingConfig rewrites an unknown
// bandwidth_package_id (or unknown object) to null so the model can be
// persisted into state before the read-back fills it with the cloud value.
func normalizeAlbLoadBalancerBillingConfig(v types.Object) types.Object {
	if v.IsNull() {
		return v
	}

	if v.IsUnknown() {
		return types.ObjectNull(albLoadBalancerBillingConfigAttrTypes())
	}

	var model AlbLoadBalancerBillingConfigModel
	var diags diag.Diagnostics
	diags.Append(v.As(context.Background(), &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() || !model.BandwidthPackageId.IsUnknown() {
		return v
	}

	model.BandwidthPackageId = types.StringNull()

	value, d := types.ObjectValue(albLoadBalancerBillingConfigAttrTypes(), map[string]attr.Value{
		"charge_type":          model.ChargeType,
		"bandwidth_package_id": model.BandwidthPackageId,
	})
	if d.HasError() {
		return v
	}

	return value
}

// flattenAlbLoadBalancerBillingConfig converts the cloud answer into the model
// object, keeping the previous value when the cloud omits the object.
//
// The API answers the unused `BandwidthPackageId` with an empty string (its
// pointer is non-nil), which is not a business value: it is normalized to null
// so a configuration that leaves the field unset is not reported as drift.
func flattenAlbLoadBalancerBillingConfig(cloud *albv20251030.LoadBalancerBillingConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return prev
	}

	bandwidthPackageId := types.StringNull()
	if cloud.BandwidthPackageId != nil && *cloud.BandwidthPackageId != "" {
		bandwidthPackageId = types.StringValue(*cloud.BandwidthPackageId)
	}

	value, d := types.ObjectValue(albLoadBalancerBillingConfigAttrTypes(), map[string]attr.Value{
		"charge_type":          fwHelper.StringPointerValueOrNull(cloud.ChargeType),
		"bandwidth_package_id": bandwidthPackageId,
	})
	diags.Append(d...)

	return value
}

// flattenAlbLoadBalancerZoneMappings converts the cloud answer into the
// zone_mappings set, keeping the previous value when the cloud omits the list.
func flattenAlbLoadBalancerZoneMappings(ctx context.Context, cloud []*albv20251030.ZoneMappingInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	if cloud == nil {
		return prev
	}

	models := make([]AlbLoadBalancerZoneMappingModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		models = append(models, AlbLoadBalancerZoneMappingModel{
			SubnetId: fwHelper.StringPointerValueOrNull(item.SubnetId),
			ZoneId:   fwHelper.StringPointerValueOrNull(item.ZoneId),
		})
	}

	elemType := types.ObjectType{AttrTypes: albLoadBalancerZoneMappingAttrTypes()}
	value, d := types.SetValueFrom(ctx, elemType, models)
	diags.Append(d...)
	if d.HasError() {
		return prev
	}

	return value
}

// flattenAlbLoadBalancerTags converts the cloud answer into the tags set,
// keeping the previous value when the cloud omits the list.
func flattenAlbLoadBalancerTags(ctx context.Context, cloud []*albv20251030.TagInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	if cloud == nil {
		return prev
	}

	models := make([]AlbLoadBalancerTagModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		models = append(models, AlbLoadBalancerTagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(item.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(item.TagValue),
		})
	}

	elemType := types.ObjectType{AttrTypes: albLoadBalancerTagAttrTypes()}
	if len(models) == 0 && (prev.IsNull() || prev.IsUnknown()) {
		return types.SetNull(elemType)
	}

	value, d := types.SetValueFrom(ctx, elemType, models)
	diags.Append(d...)
	if d.HasError() {
		return prev
	}

	return value
}

// flattenAlbLoadBalancerDeletionProtection converts the cloud answer into the
// deletion_protection object, keeping the previous value when the cloud omits
// the object.
//
// `reason` is user-configurable, so it is refreshed through the *OrPrev form and
// its empty-string answer is normalized to null: keeping "" would differ from a
// configuration that omits the attribute (or clears it) on every plan.
func flattenAlbLoadBalancerDeletionProtection(cloud *albv20251030.DeletionProtectionConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return prev
	}

	prevReason := types.StringNull()
	if !prev.IsNull() && !prev.IsUnknown() {
		var model AlbLoadBalancerDeletionProtectionModel
		diags.Append(prev.As(context.Background(), &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return prev
		}

		prevReason = model.Reason
	}

	value, d := types.ObjectValue(albLoadBalancerDeletionProtectionAttrTypes(), map[string]attr.Value{
		"deletion_protection_enabled": fwHelper.BoolValueOrNull(cloud.DeletionProtectionEnabled),
		"reason":                      albLoadBalancerStringValueOrPrev(cloud.Reason, prevReason),
	})
	diags.Append(d...)

	return value
}

// flattenAlbLoadBalancerModificationProtection converts the cloud answer into
// the modification_protection object, keeping the previous value when the
// cloud omits the object.
//
// `reason` is user-configurable, so it is refreshed through the *OrPrev form and
// its empty-string answer is normalized to null: keeping "" would differ from a
// configuration that omits the attribute (or clears it) on every plan.
func flattenAlbLoadBalancerModificationProtection(cloud *albv20251030.ModificationProtectionInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return prev
	}

	prevReason := types.StringNull()
	if !prev.IsNull() && !prev.IsUnknown() {
		var model AlbLoadBalancerModificationProtectionModel
		diags.Append(prev.As(context.Background(), &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return prev
		}

		prevReason = model.Reason
	}

	// The cloud reports an empty OperatorUin (non-nil "") once the
	// modification protection is disabled; normalize it to null so the
	// state matches a configuration that omits the block.
	operatorUin := fwHelper.StringPointerValueOrNull(cloud.OperatorUin)
	if !operatorUin.IsNull() && operatorUin.ValueString() == "" {
		operatorUin = types.StringNull()
	}

	value, d := types.ObjectValue(albLoadBalancerModificationProtectionAttrTypes(), map[string]attr.Value{
		"modification_protection_enabled": fwHelper.BoolValueOrNull(cloud.ModificationProtectionEnabled),
		"operator_uin":                    operatorUin,
		"reason":                          albLoadBalancerStringValueOrPrev(cloud.Reason, prevReason),
	})
	diags.Append(d...)

	return value
}

// albLoadBalancerNonEmptyReasonValidator rejects an explicitly empty protection
// reason at plan time. Both protection APIs document a 1~255 character length,
// and the provider omits the field when it is empty, so `reason = ""` would
// otherwise be silently ignored (and never converge).
type albLoadBalancerNonEmptyReasonValidator struct{}

func (v albLoadBalancerNonEmptyReasonValidator) Description(_ context.Context) string {
	return "must be at least 1 character long when set"
}

func (v albLoadBalancerNonEmptyReasonValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v albLoadBalancerNonEmptyReasonValidator) ValidateString(_ context.Context, request validator.StringRequest, response *validator.StringResponse) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() {
		return
	}

	if request.ConfigValue.ValueString() == "" {
		response.Diagnostics.AddAttributeError(
			request.Path,
			"Invalid protection reason",
			"The reason must be 1~255 characters long. Remove the attribute to keep the current value instead of setting it to an empty string.",
		)
	}
}

// albLoadBalancerReasonPointer converts a user-configurable protection reason
// into the request pointer. Null/unknown/empty all mean "not provided": the
// documented length is 1~255 characters, so an empty string would be rejected by
// the cloud.
// albLoadBalancerDeletionProtectionEnabled reports whether the deletion
// protection object in the state carries enabled=true. The cloud always
// reports the object (even with enabled=false for an untouched instance),
// so presence alone does not mean the protection is on.
// albLoadBalancerPlanRemovalDisable marks a removed deletion-protection
// block as an explicit disable in the plan: when the configuration omits the
// block but the state carries enabled=true, the planned object becomes
// enabled=false with the placeholder reason, so the removal shows up as a
// real in-place update instead of a silent no-op. Every other shape (config
// set, never set, already disabled) keeps the plan value unchanged.
func albLoadBalancerPlanRemovalDisableDeletion(ctx context.Context, config, plan, state types.Object, diags *diag.Diagnostics) types.Object {
	if !config.IsNull() || state.IsNull() || state.IsUnknown() {
		return plan
	}
	if !albLoadBalancerDeletionProtectionEnabled(state) {
		// Already off: the removal is a no-op, keep the plan as-is.
		return plan
	}

	value, d := types.ObjectValue(albLoadBalancerDeletionProtectionAttrTypes(), map[string]attr.Value{
		"deletion_protection_enabled": types.BoolValue(false),
		"reason":                      types.StringValue(albLoadBalancerProtectionClearReason),
	})
	diags.Append(d...)
	return value
}

// albLoadBalancerPlanRemovalDisableModification is the modification-protection
// counterpart of albLoadBalancerPlanRemovalDisableDeletion; operator_uin is
// cleared because the cloud resets it when the protection is disabled.
func albLoadBalancerPlanRemovalDisableModification(ctx context.Context, config, plan, state types.Object, diags *diag.Diagnostics) types.Object {
	if !config.IsNull() || state.IsNull() || state.IsUnknown() {
		return plan
	}
	if !albLoadBalancerModificationProtectionEnabled(state) {
		// Already off: the removal is a no-op, keep the plan as-is.
		return plan
	}

	value, d := types.ObjectValue(albLoadBalancerModificationProtectionAttrTypes(), map[string]attr.Value{
		"modification_protection_enabled": types.BoolValue(false),
		"operator_uin":                    types.StringNull(),
		"reason":                          types.StringValue(albLoadBalancerProtectionClearReason),
	})
	diags.Append(d...)
	return value
}

func albLoadBalancerDeletionProtectionEnabled(v types.Object) bool {
	if v.IsNull() || v.IsUnknown() {
		return false
	}

	var model AlbLoadBalancerDeletionProtectionModel
	diags := v.As(context.Background(), &model, basetypes.ObjectAsOptions{})
	if diags.HasError() || model.DeletionProtectionEnabled.IsNull() || model.DeletionProtectionEnabled.IsUnknown() {
		return false
	}

	return model.DeletionProtectionEnabled.ValueBool()
}

// albLoadBalancerModificationProtectionEnabled reports whether the
// modification protection object in the state carries enabled=true. The
// cloud always reports the object (even with enabled=false for an untouched
// instance), so presence alone does not mean the protection is on.
func albLoadBalancerModificationProtectionEnabled(v types.Object) bool {
	if v.IsNull() || v.IsUnknown() {
		return false
	}

	var model AlbLoadBalancerModificationProtectionModel
	diags := v.As(context.Background(), &model, basetypes.ObjectAsOptions{})
	if diags.HasError() || model.ModificationProtectionEnabled.IsNull() || model.ModificationProtectionEnabled.IsUnknown() {
		return false
	}

	return model.ModificationProtectionEnabled.ValueBool()
}

func albLoadBalancerReasonPointer(v types.String) *string {
	if v.IsNull() || v.IsUnknown() || v.ValueString() == "" {
		return nil
	}

	return v.ValueStringPointer()
}

// albLoadBalancerStringValueOrPrev is StringValueOrPrev with the empty string
// treated as "the cloud did not report a value": an empty reason is not a
// business value (the API documents 1~255 characters), so it must not replace
// the previous state value with "" and create a permanent diff.
func albLoadBalancerStringValueOrPrev(cloud *string, prev types.String) types.String {
	if cloud == nil || *cloud == "" {
		if prev.IsNull() || prev.IsUnknown() {
			return types.StringNull()
		}

		return prev
	}

	return types.StringValue(*cloud)
}

// applyAlbLoadBalancerDeletionProtection merges the cloud deletion protection
// into a known plan object: sub-fields the plan already knows are kept
// verbatim, unknown sub-fields adopt the cloud answer.
func applyAlbLoadBalancerDeletionProtection(ctx context.Context, plan types.Object, cloud *albv20251030.DeletionProtectionConfig, diags *diag.Diagnostics) types.Object {
	attrTypes := albLoadBalancerDeletionProtectionAttrTypes()

	if plan.IsNull() && !plan.IsUnknown() {
		return plan
	}

	enabled := types.BoolNull()
	reason := types.StringNull()

	if plan.IsUnknown() {
		enabled = types.BoolUnknown()
		reason = types.StringUnknown()
	} else {
		var model AlbLoadBalancerDeletionProtectionModel
		diags.Append(plan.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return plan
		}

		enabled = model.DeletionProtectionEnabled
		reason = model.Reason
	}

	if enabled.IsUnknown() {
		if cloud != nil {
			enabled = fwHelper.BoolValueOrNull(cloud.DeletionProtectionEnabled)
		} else {
			enabled = types.BoolNull()
		}
	}

	if reason.IsUnknown() {
		// An empty cloud reason is normalized to null, exactly like the Read
		// refresh does, so the state never holds "" for this 1~255 character
		// field.
		if cloud != nil {
			reason = albLoadBalancerStringValueOrPrev(cloud.Reason, types.StringNull())
		} else {
			reason = types.StringNull()
		}
	}

	if enabled.IsNull() && reason.IsNull() {
		return types.ObjectNull(attrTypes)
	}

	value, d := types.ObjectValue(attrTypes, map[string]attr.Value{
		"deletion_protection_enabled": enabled,
		"reason":                      reason,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan
	}

	return value
}

// applyAlbLoadBalancerModificationProtection merges the cloud modification
// protection into a known plan object: sub-fields the plan already knows are
// kept verbatim, unknown sub-fields adopt the cloud answer, and the
// computed-only operator_uin always takes the cloud value.
func applyAlbLoadBalancerModificationProtection(ctx context.Context, plan types.Object, cloud *albv20251030.ModificationProtectionInfo, diags *diag.Diagnostics) types.Object {
	attrTypes := albLoadBalancerModificationProtectionAttrTypes()

	if plan.IsNull() && !plan.IsUnknown() && cloud == nil {
		return plan
	}

	enabled := types.BoolNull()
	reason := types.StringNull()

	if plan.IsUnknown() {
		enabled = types.BoolUnknown()
		reason = types.StringUnknown()
	} else if !plan.IsNull() {
		var model AlbLoadBalancerModificationProtectionModel
		diags.Append(plan.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return plan
		}

		enabled = model.ModificationProtectionEnabled
		reason = model.Reason
	}

	if enabled.IsUnknown() {
		if cloud != nil {
			enabled = fwHelper.BoolValueOrNull(cloud.ModificationProtectionEnabled)
		} else {
			enabled = types.BoolNull()
		}
	}

	if reason.IsUnknown() {
		// An empty cloud reason is normalized to null, exactly like the Read
		// refresh does, so the state never holds "" for this 1~255 character
		// field.
		if cloud != nil {
			reason = albLoadBalancerStringValueOrPrev(cloud.Reason, types.StringNull())
		} else {
			reason = types.StringNull()
		}
	}

	operatorUin := types.StringNull()
	if cloud != nil {
		operatorUin = fwHelper.StringPointerValueOrNull(cloud.OperatorUin)
		// The cloud reports an empty OperatorUin (non-nil "") whenever the
		// protection is off; normalize it to null so the persisted state
		// matches the plan (a configuration that omits the block) instead of
		// failing the apply with an inconsistent-result error.
		if !operatorUin.IsNull() && operatorUin.ValueString() == "" {
			operatorUin = types.StringNull()
		}
	}

	if enabled.IsNull() && reason.IsNull() && operatorUin.IsNull() {
		return types.ObjectNull(attrTypes)
	}

	value, d := types.ObjectValue(attrTypes, map[string]attr.Value{
		"modification_protection_enabled": enabled,
		"operator_uin":                    operatorUin,
		"reason":                          reason,
	})
	diags.Append(d...)
	if d.HasError() {
		return plan
	}

	return value
}
