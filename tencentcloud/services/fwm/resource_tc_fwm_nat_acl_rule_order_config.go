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
	_ resource.ResourceWithConfigure   = &FwmNatAclRuleOrderConfigResource{}
	_ resource.ResourceWithImportState = &FwmNatAclRuleOrderConfigResource{}
)

// NewFwmNatAclRuleOrderConfigResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewFwmNatAclRuleOrderConfigResource() resource.Resource {
	return &FwmNatAclRuleOrderConfigResource{}
}

// FwmNatAclRuleOrderConfigResource implements resource.Resource for
// tencentcloud_fwm_nat_acl_rule_order_config. The id IS the group_id
// locator: the import writes the given string into both id and group_id, so
// the imported state satisfies the Required group_id attribute without a
// forced replacement on the next apply.
type FwmNatAclRuleOrderConfigResource struct {
	fw.ResourceWithConfigure
}

// ImportState addresses the resource by its group_id: the given string is
// stored verbatim in BOTH the id and the group_id attribute (the two are the
// same value by definition), and the lists are backfilled by the user
// configuration afterwards.
func (r *FwmNatAclRuleOrderConfigResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
	if response.Diagnostics.HasError() {
		return
	}

	var model FwmNatAclRuleOrderConfigResourceModel
	response.Diagnostics.Append(response.State.Get(ctx, &model)...)
	if response.Diagnostics.HasError() {
		return
	}

	model.GroupId = model.Id

	response.Diagnostics.Append(response.State.Set(ctx, &model)...)
}

// FwmNatAclRuleOrderConfigResourceModel maps every top-level schema
// attribute; each one appears here exactly once. The outbound and inbound
// directions are ordered independently: within each list, the rule id at
// index i (0-based) is applied with order index i + 1.
type FwmNatAclRuleOrderConfigResourceModel struct {
	Id            types.String `tfsdk:"id"`
	GroupId       types.String `tfsdk:"group_id"`
	OutRuleIdList types.List   `tfsdk:"out_rule_id_list"`
	InRuleIdList  types.List   `tfsdk:"in_rule_id_list"`
}

// Metadata reports the Terraform type name.
func (r *FwmNatAclRuleOrderConfigResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_fwm_nat_acl_rule_order_config"
}

// Schema declares the ordered rule id lists of the outbound and inbound
// directions. The two directions are independent: each list carries its own
// priority order, and the list order IS the priority order within its
// direction.
func (r *FwmNatAclRuleOrderConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to apply the priority order of Firewall Manager NAT ACL rules. " +
			"The rules are split into the outbound and inbound directions, which are ordered independently; " +
			"the list order of each list is the priority order within its direction. " +
			"Destroying this resource only removes it from state; the rules themselves live and die with their own lifecycle.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the NAT rule order config, same as the group_id attribute.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"group_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the rule group the rules belong to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"out_rule_id_list": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Ordered list of outbound rule IDs (Direction = 0). The list order is the priority order within the outbound direction.",
			},
			"in_rule_id_list": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Ordered list of inbound rule IDs (Direction = 1). The list order is the priority order within the inbound direction.",
			},
		},
	}
}

// Create applies the planned order. Before each Modify call the full rule
// body is fetched from the describe API; only the order index comes from
// the list position.
func (r *FwmNatAclRuleOrderConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan FwmNatAclRuleOrderConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.applyFwmNatAclRuleOrderConfig(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Id = plan.GroupId

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the full rule order of both directions from the cloud: it
// queries DescribeNatAclRules once per direction (Direction = 0 outbound /
// 1 inbound), sorts each direction by Sequence (first = highest priority),
// and records the resulting RuleId lists back into out_rule_id_list /
// in_rule_id_list. The id attribute is kept verbatim.
func (r *FwmNatAclRuleOrderConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state FwmNatAclRuleOrderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewFwmService(r.Client())

	describe := func(direction int64, diags *diag.Diagnostics) []string {
		request := fwmv20250611.NewDescribeNatAclRulesRequest()
		request.GroupId = fwHelper.String(state.GroupId.ValueString())
		request.Direction = fwHelper.Int64(direction)

		rules, err := service.DescribeFwmNatAclRules(ctx, request)
		if err != nil {
			diags.AddError("Error reading FWM NAT ACL rule order config", err.Error())

			return nil
		}

		type orderedRule struct {
			ruleId   string
			sequence int64
		}
		ordered := make([]orderedRule, 0, len(rules))
		for _, rule := range rules {
			if rule == nil || rule.RuleId == nil || *rule.RuleId == "" || rule.Sequence == nil {
				continue
			}

			ordered = append(ordered, orderedRule{ruleId: *rule.RuleId, sequence: *rule.Sequence})
		}
		sort.Slice(ordered, func(i, j int) bool { return ordered[i].sequence < ordered[j].sequence })

		ids := make([]string, 0, len(ordered))
		for _, item := range ordered {
			ids = append(ids, item.ruleId)
		}

		return ids
	}

	outIds := describe(0, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	inIds := describe(1, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	state.OutRuleIdList = fwmNatAclRuleOrderConfigMergeList(state.OutRuleIdList, outIds)
	state.InRuleIdList = fwmNatAclRuleOrderConfigMergeList(state.InRuleIdList, inIds)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// fwmNatAclRuleOrderConfigMergeList merges the cloud-reported ordered rule
// ids into the state list. A non-empty cloud answer always wins; an empty
// answer keeps a null state value untouched (no spurious diff) and
// downgrades a previously non-empty list to an empty one (genuine drift).
func fwmNatAclRuleOrderConfigMergeList(prev types.List, ids []string) types.List {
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

// Update applies the planned order. Shares the write path with Create
// (describe-then-modify per entry).
func (r *FwmNatAclRuleOrderConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan FwmNatAclRuleOrderConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state FwmNatAclRuleOrderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Id = state.Id

	r.applyFwmNatAclRuleOrderConfig(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is required by the resource.Resource interface. The resource only
// applies an ordering to rules it does not own, so destroying it only
// removes it from state — the rules themselves live and die with their own
// lifecycle.
func (r *FwmNatAclRuleOrderConfigResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// applyFwmNatAclRuleOrderConfig writes the planned order of both directions.
// Before each ModifyNatAclRule call, the full rule body is fetched from
// DescribeNatAclRules with a RuleId exact-match filter (plus the direction):
// the write API requires the complete rule info, and ONLY the order index
// comes from the list position (index i, 0-based, applied as i + 1). A rule
// id the cloud does not know is an error. Create and Update share this
// single write path.
func (r *FwmNatAclRuleOrderConfigResource) applyFwmNatAclRuleOrderConfig(ctx context.Context, plan *FwmNatAclRuleOrderConfigResourceModel, diags *diag.Diagnostics) {
	service := NewFwmService(r.Client())
	groupId := plan.GroupId.ValueString()

	applyList := func(list types.List, direction int64) {
		var ruleIds []string
		diags.Append(list.ElementsAs(ctx, &ruleIds, false)...)
		if diags.HasError() || len(ruleIds) == 0 {
			return
		}

		for i, ruleId := range ruleIds {
			// Exact-lookup the full rule info by RuleId (+ direction).
			describeRequest := fwmv20250611.NewDescribeNatAclRulesRequest()
			describeRequest.GroupId = fwHelper.String(groupId)
			describeRequest.Direction = fwHelper.Int64(direction)
			describeRequest.Filters = []*fwmv20250611.CommonFilter{
				{
					Name:         fwHelper.String("RuleId"),
					Values:       []*string{fwHelper.String(ruleId)},
					OperatorType: fwHelper.Int64(1),
				},
			}

			rules, err := service.DescribeFwmNatAclRules(ctx, describeRequest)
			if err != nil {
				diags.AddError("Error reading FWM NAT ACL rule order config", err.Error())

				return
			}

			if len(rules) < 1 || rules[0] == nil {
				diags.AddError(
					"Error updating FWM NAT ACL rule order config",
					fmt.Sprintf("rule %s does not exist in group %s (direction %d).", ruleId, groupId, direction),
				)

				return
			}
			rule := rules[0]

			ruleItem := fwmv20250611.NatAclRule{
				RuleId:     fwHelper.String(ruleId),
				OrderIndex: fwHelper.Int64(int64(i + 1)),
				Direction:  fwHelper.Int64(direction),
			}
			ruleItem.SourceContent = rule.SourceContent
			ruleItem.SourceType = rule.SourceType
			ruleItem.TargetContent = rule.TargetContent
			ruleItem.TargetType = rule.TargetType
			ruleItem.Port = rule.Port
			ruleItem.Protocol = rule.Protocol
			ruleItem.RuleAction = rule.RuleAction
			ruleItem.Description = rule.Description
			ruleItem.Scope = rule.Scope
			ruleItem.ParamTemplateId = rule.ParamTemplateId
			if rule.BelongMember != nil {
				ruleItem.BelongMemberId = rule.BelongMember.MemberId
			}

			request := fwmv20250611.NewModifyNatAclRuleRequest()
			request.GroupId = fwHelper.String(groupId)
			request.Rule = &ruleItem

			if err := service.ModifyFwmNatAclRule(ctx, request); err != nil {
				diags.AddError(
					"Error updating FWM NAT ACL rule order config",
					fmt.Sprintf("applying order index %d to rule %s failed: %s", i+1, ruleId, err.Error()),
				)

				return
			}
		}
	}

	applyList(plan.OutRuleIdList, 0)
	if diags.HasError() {
		return
	}

	applyList(plan.InRuleIdList, 1)
}
