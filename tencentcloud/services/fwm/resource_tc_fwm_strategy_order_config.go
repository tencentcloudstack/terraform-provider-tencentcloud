package fwm

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	fwmv20250611 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/fwm/v20250611"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. The base resource.Resource interface is
// checked implicitly by the factory return value.
var (
	_ resource.ResourceWithConfigure   = &FwmStrategyOrderConfigResource{}
	_ resource.ResourceWithImportState = &FwmStrategyOrderConfigResource{}
)

// NewFwmStrategyOrderConfigResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewFwmStrategyOrderConfigResource() resource.Resource {
	return &FwmStrategyOrderConfigResource{}
}

// FwmStrategyOrderConfigResource implements resource.Resource for
// tencentcloud_fwm_strategy_order_config.
type FwmStrategyOrderConfigResource struct {
	fw.ResourceWithConfigure
	// The state id IS the single locator value (StrategyId), so the import
	// is the shared by-id form: `terraform import ... s-12345`.
	fw.WithImportByID
}

// FwmStrategyOrderConfigResourceModel maps every top-level schema attribute;
// each one appears here exactly once. The schema mirrors the ModifyStrategy
// WRITE API input parameters (StrategyId, GroupId, Sequence, ReceiveAccount,
// ReceiveGroup) — the write request carries the receivers as plain id lists;
// the read response returns structured receiver entries whose account entries
// (receiver_type 0) map back to receive_account and whose account group
// entries (receiver_type 1, group id in Uin) map back to receive_group.
type FwmStrategyOrderConfigResourceModel struct {
	Id             types.String `tfsdk:"id"`
	StrategyId     types.String `tfsdk:"strategy_id"`
	GroupId        types.String `tfsdk:"group_id"`
	Sequence       types.Int64  `tfsdk:"sequence"`
	ReceiveAccount types.Set    `tfsdk:"receive_account"`
	ReceiveGroup   types.Set    `tfsdk:"receive_group"`
}

// Metadata reports the Terraform type name.
func (r *FwmStrategyOrderConfigResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_fwm_strategy_order_config"
}

// Schema declares the receiver and priority order of an FWM strategy. Every
// attribute name is a mechanical snake_case conversion of a ModifyStrategy
// request field key.
func (r *FwmStrategyOrderConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage the receiver accounts and priority order of a Firewall Manager strategy. " +
			"Create and update both call the ModifyStrategy API, read calls DescribeStrategies. " +
			"Destroying this resource only removes it from state; the strategy itself lives and dies with its own lifecycle.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the strategy order config, same as the strategy_id locator attribute.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// Locator attribute — Required + RequiresReplace (the StrategyId
			// entry of the write API request): pointing the configuration at
			// another strategy means a new resource.
			"strategy_id": schema.StringAttribute{
				Required:    true,
				Description: "Strategy ID the order configuration belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"group_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Rule group ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"sequence": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Priority.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			// The write API carries the receivers as plain id lists; the
			// cloud reports structured entries back, whose account entries
			// (receiver_type 0) are surfaced here.
			"receive_account": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Dispatch rule receive accounts (tenant uins).",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
			// Account group receiver entries (receiver_type 1, group id in
			// Uin) are surfaced here.
			"receive_group": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Dispatch rule receive account groups.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Create writes the order configuration for the first time. It shares the
// write path with Update because the cloud API exposes a single write
// operation.
func (r *FwmStrategyOrderConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan FwmStrategyOrderConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The state id comes straight from the locator input — never from a
	// fixed constant and never from a write response.
	strategyId := plan.StrategyId.ValueString()
	plan.Id = types.StringValue(strategyId)

	service := NewFwmService(r.Client())

	describeStrategiesRequest := fwmv20250611.NewDescribeStrategiesRequest()
	describeStrategiesRequest.Filters = fwmStrategyOrderConfigStrategyFilter(strategyId)
	currentStrategies, err := service.DescribeFwmStrategies(ctx, describeStrategiesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading FWM strategy order config before create", err.Error())

		return
	}

	if fwmStrategyOrderConfigManaged(findFwmStrategyOrderConfigStrategy(currentStrategies, strategyId)) {
		resp.Diagnostics.AddWarning(
			"Existing FWM strategy order config detected",
			fmt.Sprintf("The FWM strategy order config %s looks like it has already been modified. "+
				"Applying this configuration will overwrite it. "+
				"Run `terraform import tencentcloud_fwm_strategy_order_config.example %s` "+
				"and inspect the plan first if the existing values should be kept.",
				strategyId, strategyId),
		)
	}

	r.applyFwmStrategyOrderConfig(ctx, service, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the order configuration from the cloud.
func (r *FwmStrategyOrderConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state FwmStrategyOrderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The locator is the state id itself — no splitting needed.
	strategyId := state.Id.ValueString()

	service := NewFwmService(r.Client())

	describeStrategiesRequest := fwmv20250611.NewDescribeStrategiesRequest()
	describeStrategiesRequest.Filters = fwmStrategyOrderConfigStrategyFilter(strategyId)
	strategies, err := service.DescribeFwmStrategies(ctx, describeStrategiesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading FWM strategy order config", err.Error())

		return
	}

	strategy := findFwmStrategyOrderConfigStrategy(strategies, strategyId)
	if strategy == nil {
		// "Strategy gone" => drop from state so Terraform plans a
		// recreation; transport errors still surface as errors.
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("FWM strategy order config %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)

		return
	}

	state.StrategyId = types.StringValue(strategyId)
	refreshFwmStrategyOrderConfig(ctx, strategy, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update applies the planned configuration. Shares the write path with
// Create.
func (r *FwmStrategyOrderConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan FwmStrategyOrderConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state FwmStrategyOrderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The locator is RequiresReplace, so the id can never change here.
	plan.Id = state.Id

	service := NewFwmService(r.Client())

	r.applyFwmStrategyOrderConfig(ctx, service, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is required by the resource.Resource interface. The configuration
// belongs to its parent strategy, so destroying this resource only removes
// it from state — the strategy itself lives and dies with its own lifecycle.
func (r *FwmStrategyOrderConfigResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// applyFwmStrategyOrderConfig writes the planned configuration through the
// write API and then reads the strategy back, so every Optional+Computed
// value is known when the state is saved. The final state MUST satisfy the
// plan-equality invariant: every KNOWN planned value is kept verbatim (see
// refreshFwmStrategyOrderConfig); only the unknown planned values of a
// create (user-omitted) adopt the cloud-reported values.
func (r *FwmStrategyOrderConfigResource) applyFwmStrategyOrderConfig(ctx context.Context, service *FwmService, plan *FwmStrategyOrderConfigResourceModel, diags *diag.Diagnostics) {
	modifyStrategyRequest := fwmv20250611.NewModifyStrategyRequest()
	modifyStrategyRequest.StrategyId = fwHelper.String(plan.StrategyId.ValueString())
	modifyStrategyRequest.GroupId = fwHelper.StringPointerFromValue(plan.GroupId)
	modifyStrategyRequest.Sequence = fwHelper.Int64PointerFromValue(plan.Sequence)
	modifyStrategyRequest.ReceiveAccount = fwHelper.PointersFromSet[string](ctx, plan.ReceiveAccount, diags)
	modifyStrategyRequest.ReceiveGroup = fwHelper.PointersFromSet[string](ctx, plan.ReceiveGroup, diags)
	if diags.HasError() {
		return
	}

	if err := service.ModifyFwmStrategy(ctx, modifyStrategyRequest); err != nil {
		diags.AddError("Error updating FWM strategy order config", err.Error())

		return
	}

	describeStrategiesRequest := fwmv20250611.NewDescribeStrategiesRequest()
	describeStrategiesRequest.Filters = fwmStrategyOrderConfigStrategyFilter(plan.StrategyId.ValueString())
	strategies, err := service.DescribeFwmStrategies(ctx, describeStrategiesRequest)
	if err != nil {
		diags.AddError("Error reading FWM strategy order config after update", err.Error())

		return
	}

	strategy := findFwmStrategyOrderConfigStrategy(strategies, plan.StrategyId.ValueString())
	if strategy == nil {
		diags.AddError(
			"Error reading FWM strategy order config after update",
			fmt.Sprintf("FWM strategy order config %s not found after update.", plan.StrategyId.ValueString()),
		)

		return
	}

	// The id is the locator input — set once in Create, carried through
	// Update from state; this apply helper never touches it.
	refreshFwmStrategyOrderConfig(ctx, strategy, plan, diags)
}

// refreshFwmStrategyOrderConfig merges the cloud-reported strategy values
// into the given model. The leaves are Optional+Computed with
// UseStateForUnknown, so the merge encodes the full plan-equality invariant:
// unknown (create-time omission) -> adopt the cloud value; null or known ->
// keep the previous value verbatim (the cloud answer of the write path may
// lag the just-applied values; the drift surfaces through Read, which has no
// plan-consistency constraint and records the cloud truth freely).
func refreshFwmStrategyOrderConfig(ctx context.Context, strategy *fwmv20250611.StrategyResp, current *FwmStrategyOrderConfigResourceModel, diags *diag.Diagnostics) {
	if strategy == nil {
		return
	}

	if current.GroupId.IsUnknown() {
		current.GroupId = fwHelper.StringPointerValueOrNull(strategy.GroupId)
	}

	if current.Sequence.IsUnknown() {
		if strategy.Sequence != nil {
			current.Sequence = types.Int64Value(*strategy.Sequence)
		} else {
			current.Sequence = types.Int64Null()
		}
	}

	current.ReceiveAccount = fwmStrategyOrderConfigReceiverSet(ctx, strategy.ReceiveAccount, 0, current.ReceiveAccount, diags)
	current.ReceiveGroup = fwmStrategyOrderConfigReceiverSet(ctx, strategy.ReceiveAccount, 1, current.ReceiveGroup, diags)
}

// fwmStrategyOrderConfigReceiverSet converts the cloud-reported receiver
// entries of one receiver_type into the string id set (account entries carry
// the uin in Uin, account group entries carry the group id in Uin — same
// shape as the SDKv2 tencentcloud_fwm_strategy read). The merge encodes the
// plan-equality invariant: unknown (create-time omission) -> adopt the cloud
// values; null or known -> keep the previous value verbatim.
func fwmStrategyOrderConfigReceiverSet(ctx context.Context, cloud []*fwmv20250611.ReceiveAccount, receiverType int64, prev types.Set, diags *diag.Diagnostics) types.Set {
	if !prev.IsUnknown() {
		return prev
	}

	ids := make([]*string, 0)
	for _, item := range cloud {
		if item != nil && item.ReceiverType != nil && *item.ReceiverType == receiverType && item.Uin != nil {
			ids = append(ids, item.Uin)
		}
	}

	if len(ids) == 0 {
		return types.SetNull(types.StringType)
	}

	return fwHelper.SetFromPointers[string](ctx, types.StringType, ids, diags)
}

// fwmStrategyOrderConfigStrategyFilter builds the DescribeStrategies filter
// that addresses exactly one strategy by its id.
func fwmStrategyOrderConfigStrategyFilter(strategyId string) []*fwmv20250611.CommonFilter {
	return []*fwmv20250611.CommonFilter{
		{
			Name:         fwHelper.String("StrategyId"),
			Values:       []*string{fwHelper.String(strategyId)},
			OperatorType: fwHelper.Int64(1),
		},
	}
}

// findFwmStrategyOrderConfigStrategy picks the managed strategy from a
// describe list; "no match in the list" is not-found.
func findFwmStrategyOrderConfigStrategy(strategies []*fwmv20250611.StrategyResp, strategyId string) *fwmv20250611.StrategyResp {
	for _, item := range strategies {
		if item != nil && item.StrategyId != nil && *item.StrategyId == strategyId {
			return item
		}
	}

	return nil
}

// fwmStrategyOrderConfigManaged reports whether the cloud-side strategy has
// ever been modified, using the API's own signal (a real UpdateBy /
// UpdateTime). It powers the create-time "already managed" warning.
func fwmStrategyOrderConfigManaged(strategy *fwmv20250611.StrategyResp) bool {
	if strategy == nil {
		return false
	}

	if strategy.UpdateBy != nil && *strategy.UpdateBy != "" {
		return true
	}

	return strategy.UpdateTime != nil && *strategy.UpdateTime != "" && *strategy.UpdateTime != "0000-00-00 00:00:00"
}
