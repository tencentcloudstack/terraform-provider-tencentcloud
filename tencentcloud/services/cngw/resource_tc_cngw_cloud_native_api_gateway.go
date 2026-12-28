package cngw

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. The resource imports by its single
// gateway id, so fw.WithImportByID provides ImportState.
var (
	_ resource.ResourceWithConfigure   = &CngwCloudNativeAPIGatewayResource{}
	_ resource.ResourceWithImportState = &CngwCloudNativeAPIGatewayResource{}
)

// NewCngwCloudNativeAPIGatewayResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCngwCloudNativeAPIGatewayResource() resource.Resource {
	return &CngwCloudNativeAPIGatewayResource{}
}

// CngwCloudNativeAPIGatewayResource implements resource.Resource for
// tencentcloud_cngw_cloud_native_api_gateway.
type CngwCloudNativeAPIGatewayResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// CngwCloudNativeAPIGatewayNodeConfigModel maps the NodeConfig object.
type CngwCloudNativeAPIGatewayNodeConfigModel struct {
	Specification types.String `tfsdk:"specification"`
	Number        types.Int64  `tfsdk:"number"`
}

// CngwCloudNativeAPIGatewayVpcConfigModel maps the VpcConfig object.
type CngwCloudNativeAPIGatewayVpcConfigModel struct {
	VpcId    types.String `tfsdk:"vpc_id"`
	SubnetId types.String `tfsdk:"subnet_id"`
}

// CngwCloudNativeAPIGatewayTagModel maps one element of Tags.
type CngwCloudNativeAPIGatewayTagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// CngwCloudNativeAPIGatewayInternetConfigModel maps the InternetConfig object.
type CngwCloudNativeAPIGatewayInternetConfigModel struct {
	InternetAddressVersion  types.String `tfsdk:"internet_address_version"`
	InternetPayMode         types.String `tfsdk:"internet_pay_mode"`
	InternetMaxBandwidthOut types.Int64  `tfsdk:"internet_max_bandwidth_out"`
	Description             types.String `tfsdk:"description"`
	SlaType                 types.String `tfsdk:"sla_type"`
	MultiZoneFlag           types.Bool   `tfsdk:"multi_zone_flag"`
	MasterZoneId            types.String `tfsdk:"master_zone_id"`
	SlaveZoneId             types.String `tfsdk:"slave_zone_id"`
}

// CngwCloudNativeAPIGatewayResourceModel maps the schema attributes; each
// attribute appears exactly once.
type CngwCloudNativeAPIGatewayResourceModel struct {
	Id                      types.String           `tfsdk:"id"`
	Timeouts                resourcetimeouts.Value `tfsdk:"timeouts"`
	Name                    types.String           `tfsdk:"name"`
	Type                    types.String           `tfsdk:"type"`
	GatewayVersion          types.String           `tfsdk:"gateway_version"`
	NodeConfig              types.Object           `tfsdk:"node_config"`
	VpcConfig               types.Object           `tfsdk:"vpc_config"`
	Description             types.String           `tfsdk:"description"`
	Tags                    types.Set              `tfsdk:"tags"`
	EnableCls               types.Bool             `tfsdk:"enable_cls"`
	FeatureVersion          types.String           `tfsdk:"feature_version"`
	InternetMaxBandwidthOut types.Int64            `tfsdk:"internet_max_bandwidth_out"`
	EngineRegion            types.String           `tfsdk:"engine_region"`
	IngressClassName        types.String           `tfsdk:"ingress_class_name"`
	TradeType               types.Int64            `tfsdk:"trade_type"`
	InternetConfig          types.Object           `tfsdk:"internet_config"`
	PromId                  types.String           `tfsdk:"prom_id"`
	EnableHttpPort          types.Bool             `tfsdk:"enable_http_port"`
	DeleteProtect           types.Bool             `tfsdk:"delete_protect"`
	InternetPayMode         types.String           `tfsdk:"internet_pay_mode"`
}

func (r *CngwCloudNativeAPIGatewayResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cngw_cloud_native_api_gateway"
}

func (r *CngwCloudNativeAPIGatewayResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a CNGW cloud native API gateway.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, the cloud native API gateway instance ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// The modify API accepts the name, so the attribute carries no
			// replace modifier.
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Cloud native API gateway name, up to 60 characters.",
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "Cloud native API gateway type. Currently only `kong` is supported.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"gateway_version": schema.StringAttribute{
				Required:    true,
				Description: "Cloud native API gateway version. Reference values: `2.4.1`, `2.5.1`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// The whole NodeConfig object is create-only: no update API
			// accepts any of its fields, so the parent attribute carries the
			// replace modifier.
			"node_config": schema.SingleNestedAttribute{
				Required:    true,
				Attributes:  cngwCloudNativeAPIGatewayNodeConfigAttributes,
				Description: "Cloud native API gateway node configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			// The whole VpcConfig object is create-only.
			"vpc_config": schema.SingleNestedAttribute{
				Required:    true,
				Attributes:  cngwCloudNativeAPIGatewayVpcConfigAttributes,
				Description: "Cloud native API gateway vpc configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
			},
			// The modify API accepts the description.
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Cloud native API gateway description, up to 120 characters.",
			},
			// The modify API does not accept tags, so the attribute carries a
			// replace modifier.
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Tag list.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplaceIfConfigured(),
					setplanmodifier.UseStateForUnknown(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: cngwCloudNativeAPIGatewayTagAttributes,
				},
			},
			// EnableCls is accepted by both the create and the modify API.
			"enable_cls": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable CLS log. Default value: fasle.",
			},
			"feature_version": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Product version. Valid values: `STANDARD` (standard edition), `PROFESSIONAL` (professional edition).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"internet_max_bandwidth_out": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Public network outbound bandwidth, value range: [1,2048] Mbps.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplaceIfConfigured(),
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"engine_region": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Actual region of the instance. Default value: ap-guangzhou.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ingress_class_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Ingress class name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"trade_type": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Billing type. Reference values: 0: pay-as-you-go (default value); 1: prepaid (creating prepaid instances is not supported by the API yet).",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplaceIfConfigured(),
					int64planmodifier.UseStateForUnknown(),
				},
			},
			// The whole InternetConfig object is create-only.
			"internet_config": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Attributes:  cngwCloudNativeAPIGatewayInternetConfigAttributes,
				Description: "Public network configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplaceIfConfigured(),
					objectplanmodifier.UseStateForUnknown(),
				},
			},
			"prom_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Associated prometheus ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"enable_http_port": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable HTTP port 80 access.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplaceIfConfigured(),
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			// The modify API accepts DeleteProtect.
			"delete_protect": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable instance deletion protection. Default value: false.",
			},
			// The modify API accepts InternetPayMode.
			"internet_pay_mode": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Public network billing mode. Valid values: `BANDWIDTH` and `TRAFFIC`, which mean billing by bandwidth and by traffic.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": cngwCloudNativeAPIGatewayTimeoutsBlock(ctx),
		},
	}
}

// defaultCngwCloudNativeAPIGatewayCreateTimeout is the built-in maximum
// duration to wait for an asynchronous gateway creation when the user does not
// override it through the `timeouts` block, e.g. `timeouts { create = "30m" }`.
const defaultCngwCloudNativeAPIGatewayCreateTimeout = 30 * time.Minute

// cngwCloudNativeAPIGatewayTimeoutsBlock builds the `timeouts` block from the
// official terraform-plugin-framework-timeouts module. Only the create stage is
// declared: CreateCloudNativeAPIGateway is asynchronous and polled through
// DescribeCloudNativeAPIGateway, while the modify and delete APIs are
// synchronous.
func cngwCloudNativeAPIGatewayTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous creation task. Default is `30m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create operation."
		return nested
	}

	return block
}

// cngwCloudNativeAPIGatewayNodeConfigAttributes declares the schema of the
// NodeConfig object.
var cngwCloudNativeAPIGatewayNodeConfigAttributes = map[string]schema.Attribute{
	"specification": schema.StringAttribute{
		Required:    true,
		Description: "Node specification, value range: `1c2g`, `2c4g`, `4c8g`, `8c16g`.",
	},
	"number": schema.Int64Attribute{
		Required:    true,
		Description: "Node quantity, value range: 2-9.",
	},
}

// cngwCloudNativeAPIGatewayVpcConfigAttributes declares the schema of the
// VpcConfig object.
var cngwCloudNativeAPIGatewayVpcConfigAttributes = map[string]schema.Attribute{
	"vpc_id": schema.StringAttribute{
		Optional:    true,
		Description: "VPC ID.",
	},
	"subnet_id": schema.StringAttribute{
		Optional:    true,
		Description: "Subnet ID.",
	},
}

// cngwCloudNativeAPIGatewayTagAttributes declares the schema of one Tags
// element.
var cngwCloudNativeAPIGatewayTagAttributes = map[string]schema.Attribute{
	"tag_key": schema.StringAttribute{
		Optional:    true,
		Description: "Tag key.",
	},
	"tag_value": schema.StringAttribute{
		Optional:    true,
		Description: "Tag value.",
	},
}

// cngwCloudNativeAPIGatewayInternetConfigAttributes declares the schema of the
// InternetConfig object.
var cngwCloudNativeAPIGatewayInternetConfigAttributes = map[string]schema.Attribute{
	"internet_address_version": schema.StringAttribute{
		Optional:    true,
		Description: "Public network address version. Valid values: `IPV4` and `IPV6`. Default value: `IPV4`.",
	},
	"internet_pay_mode": schema.StringAttribute{
		Optional:    true,
		Description: "Public network billing type. Currently only `BANDWIDTH` is allowed. Default value: `BANDWIDTH`.",
	},
	"internet_max_bandwidth_out": schema.Int64Attribute{
		Optional:    true,
		Description: "Public network bandwidth.",
	},
	"description": schema.StringAttribute{
		Optional:    true,
		Description: "Load balancer description.",
	},
	"sla_type": schema.StringAttribute{
		Optional:    true,
		Description: "Load balancer specification type. Supported values: `clb.c2.medium`, `clb.c3.small`, `clb.c3.medium`, `clb.c4.small`, `clb.c4.medium`, `clb.c4.large`, `clb.c4.xlarge`. If not specified, a shared instance is used.",
	},
	"multi_zone_flag": schema.BoolAttribute{
		Optional:    true,
		Description: "Whether the load balancer spans multiple availability zones.",
	},
	"master_zone_id": schema.StringAttribute{
		Optional:    true,
		Description: "Primary availability zone.",
	},
	"slave_zone_id": schema.StringAttribute{
		Optional:    true,
		Description: "Secondary availability zone.",
	},
}

// cngwCloudNativeAPIGatewayNodeConfigAttrTypes mirrors the NodeConfig element
// type.
func cngwCloudNativeAPIGatewayNodeConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"specification": types.StringType,
		"number":        types.Int64Type,
	}
}

// cngwCloudNativeAPIGatewayVpcConfigAttrTypes mirrors the VpcConfig element
// type.
func cngwCloudNativeAPIGatewayVpcConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"vpc_id":    types.StringType,
		"subnet_id": types.StringType,
	}
}

// cngwCloudNativeAPIGatewayTagAttrType is the framework type of one Tags
// element.
func cngwCloudNativeAPIGatewayTagAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}}
}

// cngwCloudNativeAPIGatewayInternetConfigAttrTypes mirrors the InternetConfig
// element type.
func cngwCloudNativeAPIGatewayInternetConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"internet_address_version":   types.StringType,
		"internet_pay_mode":          types.StringType,
		"internet_max_bandwidth_out": types.Int64Type,
		"description":                types.StringType,
		"sla_type":                   types.StringType,
		"multi_zone_flag":            types.BoolType,
		"master_zone_id":             types.StringType,
		"slave_zone_id":              types.StringType,
	}
}

// Create handles `terraform apply` for new resources.
func (r *CngwCloudNativeAPIGatewayResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CngwCloudNativeAPIGatewayResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createCloudNativeAPIGatewayRequest := cngwv20230418.NewCreateCloudNativeAPIGatewayRequest()
	createCloudNativeAPIGatewayRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
	createCloudNativeAPIGatewayRequest.Type = fwHelper.StringPointerFromValue(plan.Type)
	createCloudNativeAPIGatewayRequest.GatewayVersion = fwHelper.StringPointerFromValue(plan.GatewayVersion)
	createCloudNativeAPIGatewayRequest.NodeConfig = expandCngwCloudNativeAPIGatewayNodeConfig(ctx, plan.NodeConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewayRequest.VpcConfig = expandCngwCloudNativeAPIGatewayVpcConfig(ctx, plan.VpcConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewayRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
	createCloudNativeAPIGatewayRequest.Tags = expandCngwCloudNativeAPIGatewayTags(ctx, plan.Tags, &resp.Diagnostics)
	createCloudNativeAPIGatewayRequest.EnableCls = fwHelper.BoolPointerFromValue(plan.EnableCls)
	createCloudNativeAPIGatewayRequest.FeatureVersion = fwHelper.StringPointerFromValue(plan.FeatureVersion)
	createCloudNativeAPIGatewayRequest.InternetMaxBandwidthOut = fwHelper.Uint64PointerFromValue(plan.InternetMaxBandwidthOut)
	createCloudNativeAPIGatewayRequest.EngineRegion = fwHelper.StringPointerFromValue(plan.EngineRegion)
	createCloudNativeAPIGatewayRequest.IngressClassName = fwHelper.StringPointerFromValue(plan.IngressClassName)
	createCloudNativeAPIGatewayRequest.TradeType = fwHelper.Int64PointerFromValue(plan.TradeType)
	createCloudNativeAPIGatewayRequest.InternetConfig = expandCngwCloudNativeAPIGatewayInternetConfig(ctx, plan.InternetConfig, &resp.Diagnostics)
	createCloudNativeAPIGatewayRequest.PromId = fwHelper.StringPointerFromValue(plan.PromId)
	createCloudNativeAPIGatewayRequest.EnableHttpPort = fwHelper.BoolPointerFromValue(plan.EnableHttpPort)
	if resp.Diagnostics.HasError() {
		return
	}

	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultCngwCloudNativeAPIGatewayCreateTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCngwService(r.Client())

	gatewayId, err := service.CreateCloudNativeAPIGateway(ctx, createCloudNativeAPIGatewayRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating CNGW cloud native API gateway",
			fmt.Sprintf("CreateCloudNativeAPIGateway failed: %v", err),
		)

		return
	}

	if gatewayId == "" {
		resp.Diagnostics.AddError(
			"Error creating CNGW cloud native API gateway",
			"CreateCloudNativeAPIGateway returned an empty gateway id.",
		)

		return
	}

	plan.Id = types.StringValue(gatewayId)

	// The create API does not accept delete_protect or internet_pay_mode, so a
	// configured value is applied with the modify API right after creation.
	deleteProtect := plan.DeleteProtect
	internetPayMode := plan.InternetPayMode

	planned := plan
	normalizeCngwCloudNativeAPIGatewayComputedUnknowns(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitCloudNativeAPIGatewayCreated(ctx, gatewayId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for CNGW cloud native API gateway creation",
			fmt.Sprintf("gateway creation wait failed: %v", err),
		)

		return
	}

	if (!deleteProtect.IsNull() && !deleteProtect.IsUnknown()) ||
		(!internetPayMode.IsNull() && !internetPayMode.IsUnknown()) {
		modifyCloudNativeAPIGatewayRequest := cngwv20230418.NewModifyCloudNativeAPIGatewayRequest()
		modifyCloudNativeAPIGatewayRequest.GatewayId = fwHelper.String(gatewayId)
		modifyCloudNativeAPIGatewayRequest.DeleteProtect = fwHelper.BoolPointerFromValue(deleteProtect)
		modifyCloudNativeAPIGatewayRequest.InternetPayMode = fwHelper.StringPointerFromValue(internetPayMode)

		if err := service.ModifyCloudNativeAPIGateway(ctx, modifyCloudNativeAPIGatewayRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error applying CNGW cloud native API gateway update-only fields",
				fmt.Sprintf("ModifyCloudNativeAPIGateway failed: %v", err),
			)

			return
		}
	}

	describeCloudNativeAPIGatewayRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayRequest()
	describeCloudNativeAPIGatewayRequest.GatewayId = fwHelper.String(gatewayId)

	item, err := service.DescribeCloudNativeAPIGateway(ctx, describeCloudNativeAPIGatewayRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW cloud native API gateway after create", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW cloud native API gateway not readable after create",
			fmt.Sprintf("gateway %s was created but cannot be read back", gatewayId),
		)

		return
	}

	applyCngwCloudNativeAPIGatewayReadBack(ctx, &planned, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CngwCloudNativeAPIGatewayResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CngwCloudNativeAPIGatewayResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId := state.Id.ValueString()

	describeCloudNativeAPIGatewayRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayRequest()
	describeCloudNativeAPIGatewayRequest.GatewayId = fwHelper.String(gatewayId)

	service := NewCngwService(r.Client())

	item, err := service.DescribeCloudNativeAPIGateway(ctx, describeCloudNativeAPIGatewayRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW cloud native API gateway", err.Error())
		return
	}

	// DescribeCloudNativeAPIGateway is an exact lookup: a nil Result means the
	// gateway no longer exists.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("CNGW cloud native API gateway %s not found, removing from state.", gatewayId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshCngwCloudNativeAPIGatewayModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *CngwCloudNativeAPIGatewayResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CngwCloudNativeAPIGatewayResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CngwCloudNativeAPIGatewayResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId := state.Id.ValueString()

	service := NewCngwService(r.Client())

	if cngwCloudNativeAPIGatewayChanged(plan, state) {
		modifyCloudNativeAPIGatewayRequest := cngwv20230418.NewModifyCloudNativeAPIGatewayRequest()
		modifyCloudNativeAPIGatewayRequest.GatewayId = fwHelper.String(gatewayId)
		modifyCloudNativeAPIGatewayRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
		modifyCloudNativeAPIGatewayRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
		modifyCloudNativeAPIGatewayRequest.EnableCls = fwHelper.BoolPointerFromValue(plan.EnableCls)
		modifyCloudNativeAPIGatewayRequest.DeleteProtect = fwHelper.BoolPointerFromValue(plan.DeleteProtect)
		modifyCloudNativeAPIGatewayRequest.InternetPayMode = fwHelper.StringPointerFromValue(plan.InternetPayMode)

		if err := service.ModifyCloudNativeAPIGateway(ctx, modifyCloudNativeAPIGatewayRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating CNGW cloud native API gateway",
				fmt.Sprintf("ModifyCloudNativeAPIGateway failed: %v", err),
			)

			return
		}
	}

	describeCloudNativeAPIGatewayRequest := cngwv20230418.NewDescribeCloudNativeAPIGatewayRequest()
	describeCloudNativeAPIGatewayRequest.GatewayId = fwHelper.String(gatewayId)

	item, err := service.DescribeCloudNativeAPIGateway(ctx, describeCloudNativeAPIGatewayRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading CNGW cloud native API gateway after update", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"CNGW cloud native API gateway not readable after update",
			fmt.Sprintf("gateway %s was updated but cannot be read back", gatewayId),
		)

		return
	}

	plan.Id = state.Id
	applyCngwCloudNativeAPIGatewayReadBack(ctx, &plan, item, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *CngwCloudNativeAPIGatewayResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CngwCloudNativeAPIGatewayResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId := state.Id.ValueString()

	deleteCloudNativeAPIGatewayRequest := cngwv20230418.NewDeleteCloudNativeAPIGatewayRequest()
	deleteCloudNativeAPIGatewayRequest.GatewayId = fwHelper.String(gatewayId)

	service := NewCngwService(r.Client())

	if err := service.DeleteCloudNativeAPIGateway(ctx, deleteCloudNativeAPIGatewayRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting CNGW cloud native API gateway",
			fmt.Sprintf("DeleteCloudNativeAPIGateway failed: %v", err),
		)

		return
	}
}

// cngwCloudNativeAPIGatewayChanged reports whether any attribute the modify
// API covers differs between the plan and the state. An unknown planned value
// is not a change: the framework marks a config-omitted Optional+Computed
// attribute unknown whenever the plan changes.
func cngwCloudNativeAPIGatewayChanged(plan, state CngwCloudNativeAPIGatewayResourceModel) bool {
	if !plan.Name.Equal(state.Name) {
		return true
	}

	if cngwCloudNativeAPIGatewayStringChanged(plan.Description, state.Description) ||
		cngwCloudNativeAPIGatewayBoolChanged(plan.EnableCls, state.EnableCls) ||
		cngwCloudNativeAPIGatewayBoolChanged(plan.DeleteProtect, state.DeleteProtect) ||
		cngwCloudNativeAPIGatewayStringChanged(plan.InternetPayMode, state.InternetPayMode) {
		return true
	}

	return false
}

// cngwCloudNativeAPIGatewayStringChanged reports whether a string attribute
// has a KNOWN plan value that differs from the state.
func cngwCloudNativeAPIGatewayStringChanged(plan, state types.String) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// cngwCloudNativeAPIGatewayBoolChanged is
// cngwCloudNativeAPIGatewayStringChanged for bool.
func cngwCloudNativeAPIGatewayBoolChanged(plan, state types.Bool) bool {
	if plan.IsUnknown() {
		return false
	}

	return !plan.Equal(state)
}

// refreshCngwCloudNativeAPIGatewayModel copies cloud-owned fields into the
// model for READ (refresh / import): the cloud truth is recorded, drift
// becomes visible. It is never called from the apply path.
func refreshCngwCloudNativeAPIGatewayModel(ctx context.Context, m *CngwCloudNativeAPIGatewayResourceModel, item *cngwv20230418.DescribeCloudNativeAPIGatewayResult) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.Type = fwHelper.StringValueOrPrev(item.Type, m.Type)
	m.GatewayVersion = fwHelper.StringValueOrPrev(item.GatewayVersion, m.GatewayVersion)
	m.NodeConfig = flattenCngwCloudNativeAPIGatewayNodeConfig(ctx, item.NodeConfig, m.NodeConfig, &diags)
	m.VpcConfig = flattenCngwCloudNativeAPIGatewayVpcConfig(ctx, item.VpcConfig, m.VpcConfig, &diags)
	m.Description = fwHelper.StringValueOrPrev(item.Description, m.Description)
	m.Tags = flattenCngwCloudNativeAPIGatewayTags(ctx, item.Tags, m.Tags, &diags)
	m.EnableCls = fwHelper.BoolValueOrPrev(item.EnableCls, m.EnableCls)
	m.FeatureVersion = fwHelper.StringValueOrPrev(item.FeatureVersion, m.FeatureVersion)
	m.InternetMaxBandwidthOut = fwHelper.Int64ValueFromUintOrPrev(item.InternetMaxBandwidthOut, m.InternetMaxBandwidthOut)
	m.EngineRegion = fwHelper.StringValueOrPrev(item.EngineRegion, m.EngineRegion)
	m.IngressClassName = fwHelper.StringValueOrPrev(item.IngressClassName, m.IngressClassName)
	m.TradeType = fwHelper.Int64ValueOrPrev(item.TradeType, m.TradeType)
	m.DeleteProtect = fwHelper.BoolValueOrPrev(item.DeleteProtect, m.DeleteProtect)
	m.InternetPayMode = fwHelper.StringValueOrPrev(item.InternetPayMode, m.InternetPayMode)
	// The InternetConfig object has no describe counterpart in the response, so
	// the configured value is kept from the previous state.

	return diags
}

// applyCngwCloudNativeAPIGatewayReadBack merges the post-write read-back into
// the PLANNED model for Create and Update: a KNOWN planned value stays
// verbatim, and an UNKNOWN planned value adopts the cloud value.
func applyCngwCloudNativeAPIGatewayReadBack(ctx context.Context, m *CngwCloudNativeAPIGatewayResourceModel, item *cngwv20230418.DescribeCloudNativeAPIGatewayResult, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.Description.IsUnknown() {
		m.Description = fwHelper.StringPointerValueOrNull(item.Description)
	}

	if m.Tags.IsUnknown() {
		m.Tags = flattenCngwCloudNativeAPIGatewayTags(ctx, item.Tags, types.SetNull(cngwCloudNativeAPIGatewayTagAttrType()), diags)
	}

	if m.EnableCls.IsUnknown() {
		m.EnableCls = fwHelper.BoolValueOrNull(item.EnableCls)
	}

	if m.FeatureVersion.IsUnknown() {
		m.FeatureVersion = fwHelper.StringPointerValueOrNull(item.FeatureVersion)
	}

	if m.InternetMaxBandwidthOut.IsUnknown() {
		m.InternetMaxBandwidthOut = fwHelper.Int64ValueFromUint(item.InternetMaxBandwidthOut)
	}

	if m.EngineRegion.IsUnknown() {
		m.EngineRegion = fwHelper.StringPointerValueOrNull(item.EngineRegion)
	}

	if m.IngressClassName.IsUnknown() {
		m.IngressClassName = fwHelper.StringPointerValueOrNull(item.IngressClassName)
	}

	if m.TradeType.IsUnknown() {
		m.TradeType = fwHelper.Int64ValueOrNull(item.TradeType)
	}

	if m.DeleteProtect.IsUnknown() {
		m.DeleteProtect = fwHelper.BoolValueOrNull(item.DeleteProtect)
	}

	if m.InternetPayMode.IsUnknown() {
		m.InternetPayMode = fwHelper.StringPointerValueOrNull(item.InternetPayMode)
	}

	// The describe API returns no public network configuration, so an omitted
	// internet_config is resolved to null instead of staying unknown.
	if m.InternetConfig.IsUnknown() {
		m.InternetConfig = types.ObjectNull(cngwCloudNativeAPIGatewayInternetConfigAttrTypes())
	}
}

// normalizeCngwCloudNativeAPIGatewayComputedUnknowns rewrites unknown
// attributes to typed nulls so the model can be persisted into state before
// the read-back fills them with the cloud-side values.
func normalizeCngwCloudNativeAPIGatewayComputedUnknowns(m *CngwCloudNativeAPIGatewayResourceModel) {
	if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}

	if m.Tags.IsUnknown() {
		m.Tags = types.SetNull(cngwCloudNativeAPIGatewayTagAttrType())
	}

	if m.EnableCls.IsUnknown() {
		m.EnableCls = types.BoolNull()
	}

	if m.FeatureVersion.IsUnknown() {
		m.FeatureVersion = types.StringNull()
	}

	if m.InternetMaxBandwidthOut.IsUnknown() {
		m.InternetMaxBandwidthOut = types.Int64Null()
	}

	if m.EngineRegion.IsUnknown() {
		m.EngineRegion = types.StringNull()
	}

	if m.IngressClassName.IsUnknown() {
		m.IngressClassName = types.StringNull()
	}

	if m.TradeType.IsUnknown() {
		m.TradeType = types.Int64Null()
	}

	if m.InternetConfig.IsUnknown() {
		m.InternetConfig = types.ObjectNull(cngwCloudNativeAPIGatewayInternetConfigAttrTypes())
	}

	if m.PromId.IsUnknown() {
		m.PromId = types.StringNull()
	}

	if m.EnableHttpPort.IsUnknown() {
		m.EnableHttpPort = types.BoolNull()
	}

	if m.DeleteProtect.IsUnknown() {
		m.DeleteProtect = types.BoolNull()
	}

	if m.InternetPayMode.IsUnknown() {
		m.InternetPayMode = types.StringNull()
	}
}

// expandCngwCloudNativeAPIGatewayNodeConfig converts node_config into the SDK
// structure.
func expandCngwCloudNativeAPIGatewayNodeConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.CloudNativeAPIGatewayNodeConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwCloudNativeAPIGatewayNodeConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.CloudNativeAPIGatewayNodeConfig{
		Specification: fwHelper.StringPointerFromValue(model.Specification),
		Number:        fwHelper.Int64PointerFromValue(model.Number),
	}
}

// flattenCngwCloudNativeAPIGatewayNodeConfig converts the cloud NodeConfig into
// the model object.
func flattenCngwCloudNativeAPIGatewayNodeConfig(ctx context.Context, cloud *cngwv20230418.CloudNativeAPIGatewayNodeConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwCloudNativeAPIGatewayNodeConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwCloudNativeAPIGatewayNodeConfigModel{
		Specification: types.StringNull(),
		Number:        types.Int64Null(),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwCloudNativeAPIGatewayNodeConfigModel{
		Specification: fwHelper.StringValueOrPrevEmptyAsNull(cloud.Specification, model.Specification),
		Number:        fwHelper.Int64ValueOrPrev(cloud.Number, model.Number),
	}

	return cngwCloudNativeAPIGatewayFlattenObject(ctx, attrTypes, merged, diags)
}

// flattenCngwCloudNativeAPIGatewayVpcConfig converts the cloud VpcConfig into
// the model object.
func flattenCngwCloudNativeAPIGatewayVpcConfig(ctx context.Context, cloud *cngwv20230418.CloudNativeAPIGatewayVpcConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	attrTypes := cngwCloudNativeAPIGatewayVpcConfigAttrTypes()
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(attrTypes)
		}

		return prev
	}

	model := CngwCloudNativeAPIGatewayVpcConfigModel{
		VpcId:    types.StringNull(),
		SubnetId: types.StringNull(),
	}
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(attrTypes)
		}
	}

	merged := CngwCloudNativeAPIGatewayVpcConfigModel{
		VpcId:    fwHelper.StringValueOrPrevEmptyAsNull(cloud.VpcId, model.VpcId),
		SubnetId: fwHelper.StringValueOrPrevEmptyAsNull(cloud.SubnetId, model.SubnetId),
	}

	return cngwCloudNativeAPIGatewayFlattenObject(ctx, attrTypes, merged, diags)
}

// cngwCloudNativeAPIGatewayFlattenObject builds a nested object and normalizes
// an all-null object to a typed null so the state matches a configuration that
// omits the object.
func cngwCloudNativeAPIGatewayFlattenObject(ctx context.Context, attrTypes map[string]attr.Type, model interface{}, diags *diag.Diagnostics) types.Object {
	result, objectDiags := types.ObjectValueFrom(ctx, attrTypes, model)
	diags.Append(objectDiags...)
	if result.IsNull() || result.IsUnknown() {
		return result
	}

	for _, value := range result.Attributes() {
		if !value.IsNull() {
			return result
		}
	}

	return types.ObjectNull(attrTypes)
}

// expandCngwCloudNativeAPIGatewayVpcConfig converts vpc_config into the SDK
// structure.
func expandCngwCloudNativeAPIGatewayVpcConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.CloudNativeAPIGatewayVpcConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwCloudNativeAPIGatewayVpcConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.CloudNativeAPIGatewayVpcConfig{
		VpcId:    fwHelper.StringPointerFromValue(model.VpcId),
		SubnetId: fwHelper.StringPointerFromValue(model.SubnetId),
	}
}

// expandCngwCloudNativeAPIGatewayTags converts tags into the SDK structure.
func expandCngwCloudNativeAPIGatewayTags(ctx context.Context, value types.Set, diags *diag.Diagnostics) []*cngwv20230418.InstanceTagInfo {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []CngwCloudNativeAPIGatewayTagModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	tags := make([]*cngwv20230418.InstanceTagInfo, 0, len(items))
	for _, item := range items {
		tags = append(tags, &cngwv20230418.InstanceTagInfo{
			TagKey:   fwHelper.StringPointerFromValue(item.TagKey),
			TagValue: fwHelper.StringPointerFromValue(item.TagValue),
		})
	}

	return tags
}

// flattenCngwCloudNativeAPIGatewayTags converts the cloud Tags into the model
// set.
func flattenCngwCloudNativeAPIGatewayTags(ctx context.Context, cloud []*cngwv20230418.InstanceTagInfo, prev types.Set, diags *diag.Diagnostics) types.Set {
	elemType := cngwCloudNativeAPIGatewayTagAttrType()
	if len(cloud) == 0 {
		if prev.IsNull() || prev.IsUnknown() {
			return types.SetNull(elemType)
		}

		if len(prev.Elements()) == 0 {
			return prev
		}

		return types.SetNull(elemType)
	}

	values := make([]CngwCloudNativeAPIGatewayTagModel, 0, len(cloud))
	for _, item := range cloud {
		if item == nil {
			continue
		}

		values = append(values, CngwCloudNativeAPIGatewayTagModel{
			TagKey:   fwHelper.StringValueOrPrevEmptyAsNull(item.TagKey, types.StringNull()),
			TagValue: fwHelper.StringValueOrPrevEmptyAsNull(item.TagValue, types.StringNull()),
		})
	}

	set, setDiags := types.SetValueFrom(ctx, elemType, values)
	diags.Append(setDiags...)

	return set
}

// expandCngwCloudNativeAPIGatewayInternetConfig converts internet_config into
// the SDK structure.
func expandCngwCloudNativeAPIGatewayInternetConfig(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cngwv20230418.InternetConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model CngwCloudNativeAPIGatewayInternetConfigModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cngwv20230418.InternetConfig{
		InternetAddressVersion:  fwHelper.StringPointerFromValue(model.InternetAddressVersion),
		InternetPayMode:         fwHelper.StringPointerFromValue(model.InternetPayMode),
		InternetMaxBandwidthOut: fwHelper.Uint64PointerFromValue(model.InternetMaxBandwidthOut),
		Description:             fwHelper.StringPointerFromValue(model.Description),
		SlaType:                 fwHelper.StringPointerFromValue(model.SlaType),
		MultiZoneFlag:           fwHelper.BoolPointerFromValue(model.MultiZoneFlag),
		MasterZoneId:            fwHelper.StringPointerFromValue(model.MasterZoneId),
		SlaveZoneId:             fwHelper.StringPointerFromValue(model.SlaveZoneId),
	}
}
