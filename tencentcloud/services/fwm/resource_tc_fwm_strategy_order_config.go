package fwm

import (
	"context"
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	fwmv20250611 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/fwm/v20250611"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. The base resource.Resource interface is
// checked implicitly by the factory return value.
var (
	_ resource.ResourceWithConfigure = &FwmStrategyOrderConfigResource{}
)

// NewFwmStrategyOrderConfigResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewFwmStrategyOrderConfigResource() resource.Resource {
	return &FwmStrategyOrderConfigResource{}
}

// FwmStrategyOrderConfigResource implements resource.Resource for
// tencentcloud_fwm_strategy_order_config. The id IS the product locator: the
// import writes the given string into both id and product, so the imported
// state satisfies the Required product attribute without a forced
// replacement on the next apply.
type FwmStrategyOrderConfigResource struct {
	fw.ResourceWithConfigure
}

// ImportState addresses the resource by its product: the given string is
// stored verbatim in BOTH the id and the product attribute (the two are the
// same value by definition), and the lists are backfilled by the user
// configuration afterwards.
func (r *FwmStrategyOrderConfigResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
	if response.Diagnostics.HasError() {
		return
	}

	var model FwmStrategyOrderConfigResourceModel
	response.Diagnostics.Append(response.State.Get(ctx, &model)...)
	if response.Diagnostics.HasError() {
		return
	}

	model.Product = model.Id

	response.Diagnostics.Append(response.State.Set(ctx, &model)...)
}

// FwmStrategyOrderConfigResourceModel maps every top-level schema attribute;
// each one appears here exactly once. The ordered lists are applied through
// the ModifyStrategy WRITE API; the pre and post areas are ordered
// independently (each list restarts its order at the first position).
type FwmStrategyOrderConfigResourceModel struct {
	Id                 types.String `tfsdk:"id"`
	Product            types.String `tfsdk:"product"`
	PreStrategyIdList  types.List   `tfsdk:"pre_strategy_id_list"`
	PostStrategyIdList types.List   `tfsdk:"post_strategy_id_list"`
}

// Metadata reports the Terraform type name.
func (r *FwmStrategyOrderConfigResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_fwm_strategy_order_config"
}

// Schema declares the ordered strategy id lists of the pre and post exec
// areas. The two areas are independent: each list carries its own priority
// order, and the list order IS the priority order within its area.
func (r *FwmStrategyOrderConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to apply the priority order of Firewall Manager strategies. " +
			"The strategies are split into the pre and post exec areas, which are ordered independently; " +
			"the list order of each list is the priority order within its area. " +
			"Destroying this resource only removes it from state; the strategies themselves live and die with their own lifecycle.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the strategy order config, same as the product attribute.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"product": schema.StringAttribute{
				Required:    true,
				Description: "Product the strategies belong to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"pre_strategy_id_list": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Ordered list of pre strategy IDs. The list order is the priority order within the pre area.",
			},
			"post_strategy_id_list": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Ordered list of post strategy IDs. The list order is the priority order within the post area.",
			},
		},
	}
}

// Create applies the planned order. Each list entry gets one ModifyStrategy
// call; the entry position (1-based) is the Sequence. No pre-query is
// needed — the write API is the single source of truth for the order.
func (r *FwmStrategyOrderConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan FwmStrategyOrderConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.applyFwmStrategyOrderConfig(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// The state id is the product locator — never a random token.
	plan.Id = plan.Product

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the full strategy order of both exec areas from the cloud:
// it queries DescribeStrategies once per area (ExecArea = pre / post; the
// service helper paginates), sorts each area by Sequence (first = highest
// priority), and records the resulting StrategyId lists back into
// pre_strategy_id_list / post_strategy_id_list. The id attribute is kept
// verbatim.
func (r *FwmStrategyOrderConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state FwmStrategyOrderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewFwmService(r.Client())

	preIds := r.describeOrderedStrategyIds(ctx, service, state.Product.ValueString(), "pre", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	postIds := r.describeOrderedStrategyIds(ctx, service, state.Product.ValueString(), "post", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	state.PreStrategyIdList = fwmStrategyOrderConfigMergeList(state.PreStrategyIdList, preIds)
	state.PostStrategyIdList = fwmStrategyOrderConfigMergeList(state.PostStrategyIdList, postIds)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// fwmStrategyOrderConfigMergeList merges the cloud-reported ordered strategy
// ids into the state list. A non-empty cloud answer always wins; an empty
// answer keeps a null state value untouched (no spurious diff) and
// downgrades a previously non-empty list to an empty one (genuine drift).
func fwmStrategyOrderConfigMergeList(prev types.List, ids []string) types.List {
	if len(ids) > 0 {
		values := make([]attr.Value, 0, len(ids))
		for _, id := range ids {
			values = append(values, types.StringValue(id))
		}

		return types.ListValueMust(types.StringType, values)
	}

	if prev.IsNull() {
		return prev
	}

	return types.ListValueMust(types.StringType, []attr.Value{})
}

// describeOrderedStrategyIds queries ALL strategies of one exec area
// (ExecArea is required by the cloud API, Product scopes the query to the
// configured product) and returns their strategy ids in Sequence order
// (first = highest priority). Entries without a Sequence or a StrategyId are
// skipped: they were never ordered.
func (r *FwmStrategyOrderConfigResource) describeOrderedStrategyIds(ctx context.Context, service *FwmService, product, execArea string, diags *diag.Diagnostics) []string {
	request := fwmv20250611.NewDescribeStrategiesRequest()
	request.Product = fwHelper.String(product)
	request.ExecArea = fwHelper.String(execArea)

	strategies, err := service.DescribeFwmStrategies(ctx, request)
	if err != nil {
		diags.AddError("Error reading FWM strategy order config", err.Error())

		return nil
	}

	type orderedStrategy struct {
		strategyId string
		sequence   int64
	}
	ordered := make([]orderedStrategy, 0, len(strategies))
	for _, strategy := range strategies {
		if strategy == nil || strategy.StrategyId == nil || *strategy.StrategyId == "" || strategy.Sequence == nil {
			continue
		}

		ordered = append(ordered, orderedStrategy{strategyId: *strategy.StrategyId, sequence: *strategy.Sequence})
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].sequence < ordered[j].sequence })

	ids := make([]string, 0, len(ordered))
	for _, item := range ordered {
		ids = append(ids, item.strategyId)
	}

	return ids
}

// Update applies the planned order. Shares the write path with Create.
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

	plan.Id = state.Id

	r.applyFwmStrategyOrderConfig(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is required by the resource.Resource interface. The resource only
// applies an ordering to strategies it does not own, so destroying it only
// removes it from state — the strategies themselves live and die with their
// own lifecycle.
func (r *FwmStrategyOrderConfigResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// applyFwmStrategyOrderConfig writes the planned order of both exec areas.
// The pre and post areas are ordered independently: within each list, the
// entry at index i (0-based) is applied with Sequence = i + 1, i.e. the order
// starts at 1. Create and Update share this single write path.
func (r *FwmStrategyOrderConfigResource) applyFwmStrategyOrderConfig(ctx context.Context, plan *FwmStrategyOrderConfigResourceModel, diags *diag.Diagnostics) {
	service := NewFwmService(r.Client())

	r.applyFwmStrategyOrderConfigList(ctx, service, plan.PreStrategyIdList, diags)
	if diags.HasError() {
		return
	}

	r.applyFwmStrategyOrderConfigList(ctx, service, plan.PostStrategyIdList, diags)
}

// applyFwmStrategyOrderConfigList writes one ordered list: strategy id at
// index i (0-based) is applied with Sequence = i + 1, i.e. the order starts
// at 1.
func (r *FwmStrategyOrderConfigResource) applyFwmStrategyOrderConfigList(ctx context.Context, service *FwmService, list types.List, diags *diag.Diagnostics) {
	var strategyIds []string
	diags.Append(list.ElementsAs(ctx, &strategyIds, false)...)
	if diags.HasError() {
		return
	}

	for i, strategyId := range strategyIds {
		modifyStrategyRequest := fwmv20250611.NewModifyStrategyRequest()
		modifyStrategyRequest.StrategyId = fwHelper.String(strategyId)
		modifyStrategyRequest.Sequence = fwHelper.Int64(int64(i + 1))

		if err := service.ModifyFwmStrategy(ctx, modifyStrategyRequest); err != nil {
			diags.AddError(
				"Error updating FWM strategy order config",
				fmt.Sprintf("applying sequence %d to strategy %s failed: %s", i+1, strategyId, err.Error()),
			)

			return
		}
	}
}
