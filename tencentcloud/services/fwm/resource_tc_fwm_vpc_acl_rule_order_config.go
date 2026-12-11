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
	_ resource.ResourceWithConfigure   = &FwmVpcAclRuleOrderConfigResource{}
	_ resource.ResourceWithImportState = &FwmVpcAclRuleOrderConfigResource{}
)

// NewFwmVpcAclRuleOrderConfigResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewFwmVpcAclRuleOrderConfigResource() resource.Resource {
	return &FwmVpcAclRuleOrderConfigResource{}
}

// FwmVpcAclRuleOrderConfigResource implements resource.Resource for
// tencentcloud_fwm_vpc_acl_rule_order_config. The id IS the group_id
// locator: the import writes the given string into both id and group_id, so
// the imported state satisfies the Required group_id attribute without a
// forced replacement on the next apply.
type FwmVpcAclRuleOrderConfigResource struct {
	fw.ResourceWithConfigure
}

// ImportState addresses the resource by its group_id: the given string is
// stored verbatim in BOTH the id and the group_id attribute (the two are the
// same value by definition), and the lists are backfilled by the user
// configuration afterwards.
func (r *FwmVpcAclRuleOrderConfigResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
	if response.Diagnostics.HasError() {
		return
	}

	var model FwmVpcAclRuleOrderConfigResourceModel
	response.Diagnostics.Append(response.State.Get(ctx, &model)...)
	if response.Diagnostics.HasError() {
		return
	}

	model.GroupId = model.Id

	response.Diagnostics.Append(response.State.Set(ctx, &model)...)
}

// FwmVpcAclRuleOrderConfigResourceModel maps every top-level schema
// attribute; each one appears here exactly once. Within the list, the rule
// id at index i (0-based) is applied with order index i + 1.
type FwmVpcAclRuleOrderConfigResourceModel struct {
	Id         types.String `tfsdk:"id"`
	GroupId    types.String `tfsdk:"group_id"`
	RuleIdList types.List   `tfsdk:"rule_id_list"`
}

// Metadata reports the Terraform type name.
func (r *FwmVpcAclRuleOrderConfigResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_fwm_vpc_acl_rule_order_config"
}

// Schema declares the ordered rule id list of the VPC ACL. The list order IS
// the priority order.
func (r *FwmVpcAclRuleOrderConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to apply the priority order of Firewall Manager VPC ACL rules. " +
			"The list order of rule_id_list is the priority order. " +
			"Destroying this resource only removes it from state; the rules themselves live and die with their own lifecycle.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the VPC rule order config, same as the group_id attribute.",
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
			"rule_id_list": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Ordered list of rule IDs. The list order is the priority order.",
			},
		},
	}
}

// Create applies the planned order. Before each Modify call the full rule
// body is fetched from the describe API; only the order index comes from
// the list position.
func (r *FwmVpcAclRuleOrderConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan FwmVpcAclRuleOrderConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.applyFwmVpcAclRuleOrderConfig(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Id = plan.GroupId

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the full rule order from the cloud: it queries
// DescribeVpcAclRules (the service helper paginates), sorts the rules by
// Sequence (first = highest priority), and records the resulting RuleId list
// back into rule_id_list. The id attribute is kept verbatim.
func (r *FwmVpcAclRuleOrderConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state FwmVpcAclRuleOrderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewFwmService(r.Client())

	request := fwmv20250611.NewDescribeVpcAclRulesRequest()
	request.GroupId = fwHelper.String(state.GroupId.ValueString())

	rules, err := service.DescribeFwmVpcAclRules(ctx, request)
	if err != nil {
		resp.Diagnostics.AddError("Error reading FWM VPC ACL rule order config", err.Error())

		return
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

	state.RuleIdList = fwmVpcAclRuleOrderConfigMergeList(state.RuleIdList, ids)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// fwmVpcAclRuleOrderConfigMergeList merges the cloud-reported ordered rule
// ids into the state list. A non-empty cloud answer always wins; an empty
// answer keeps a null state value untouched (no spurious diff) and
// downgrades a previously non-empty list to an empty one (genuine drift).
func fwmVpcAclRuleOrderConfigMergeList(prev types.List, ids []string) types.List {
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
func (r *FwmVpcAclRuleOrderConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan FwmVpcAclRuleOrderConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state FwmVpcAclRuleOrderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Id = state.Id

	r.applyFwmVpcAclRuleOrderConfig(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete is required by the resource.Resource interface. The resource only
// applies an ordering to rules it does not own, so destroying it only
// removes it from state — the rules themselves live and die with their own
// lifecycle.
func (r *FwmVpcAclRuleOrderConfigResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// applyFwmVpcAclRuleOrderConfig writes the planned order. Before each
// ModifyVpcAclRule call, the full rule body is fetched from
// DescribeVpcAclRules with a RuleId exact-match filter: the write API
// requires the complete rule info, and ONLY the order index comes from the
// list position (index i, 0-based, applied as i + 1). A rule id the cloud
// does not know is an error. Create and Update share this single write path.
func (r *FwmVpcAclRuleOrderConfigResource) applyFwmVpcAclRuleOrderConfig(ctx context.Context, plan *FwmVpcAclRuleOrderConfigResourceModel, diags *diag.Diagnostics) {
	service := NewFwmService(r.Client())
	groupId := plan.GroupId.ValueString()

	var ruleIds []string
	diags.Append(plan.RuleIdList.ElementsAs(ctx, &ruleIds, false)...)
	if diags.HasError() || len(ruleIds) == 0 {
		return
	}

	for i, ruleId := range ruleIds {
		// Exact-lookup the full rule info by RuleId.
		describeRequest := fwmv20250611.NewDescribeVpcAclRulesRequest()
		describeRequest.GroupId = fwHelper.String(groupId)
		describeRequest.Filters = []*fwmv20250611.CommonFilter{
			{
				Name:         fwHelper.String("RuleId"),
				Values:       []*string{fwHelper.String(ruleId)},
				OperatorType: fwHelper.Int64(1),
			},
		}

		rules, err := service.DescribeFwmVpcAclRules(ctx, describeRequest)
		if err != nil {
			diags.AddError("Error reading FWM VPC ACL rule order config", err.Error())

			return
		}

		if len(rules) < 1 || rules[0] == nil {
			diags.AddError(
				"Error updating FWM VPC ACL rule order config",
				fmt.Sprintf("rule %s does not exist in group %s.", ruleId, groupId),
			)

			return
		}
		rule := rules[0]

		ruleItem := fwmv20250611.VpcAclRule{
			RuleId:     fwHelper.String(ruleId),
			OrderIndex: fwHelper.Int64(int64(i + 1)),
		}
		ruleItem.SourceContent = rule.SourceContent
		ruleItem.SourceType = rule.SourceType
		ruleItem.DestContent = rule.DestContent
		ruleItem.DestType = rule.DestType
		ruleItem.Port = rule.Port
		ruleItem.Protocol = rule.Protocol
		ruleItem.RuleAction = rule.RuleAction
		ruleItem.Description = rule.Description
		ruleItem.ParamTemplateId = rule.ParamTemplateId
		ruleItem.EdgeId = rule.EdgeId
		ruleItem.FwGroupId = rule.FwGroupId
		if rule.BelongMember != nil {
			ruleItem.BelongMemberId = rule.BelongMember.MemberId
		}

		request := fwmv20250611.NewModifyVpcAclRuleRequest()
		request.GroupId = fwHelper.String(groupId)
		request.Rule = &ruleItem

		if err := service.ModifyFwmVpcAclRule(ctx, request); err != nil {
			diags.AddError(
				"Error updating FWM VPC ACL rule order config",
				fmt.Sprintf("applying order index %d to rule %s failed: %s", i+1, ruleId, err.Error()),
			)

			return
		}
	}
}
