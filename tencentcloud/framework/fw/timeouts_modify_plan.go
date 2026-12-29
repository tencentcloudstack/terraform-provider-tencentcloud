package fw

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
)

// timeoutsStageLocation holds the `timeouts` block as observed in one of the
// ModifyPlan holders (state / plan / config).
type timeoutsStageLocation struct {
	value    resourcetimeouts.Value
	attrType map[string]attr.Type
	known    bool
}

// TimeoutsModifyPlan reconciles the `timeouts` block of a resource by DURATION
// semantics instead of literal string comparison.
//
// Every framework resource in this provider declares `timeouts` through the
// official terraform-plugin-framework-timeouts module, whose stage attributes
// are pure Optional: the built-in default is applied in code
// (`plan.Timeouts.Create(ctx, default)`) and never written into state
// (`ImportState` leaves the block null). That shape leaves one cosmetic diff
// behind: the user may spell the same wait budget differently from the value
// recorded in state, e.g. `15m` vs `15m0s` vs `900s`, and Terraform plans a
// `~ timeouts` in-place update for it.
//
// This helper removes exactly that diff: a stage whose configured duration
// parses (`time.ParseDuration`) to the duration stored in state keeps the
// state spelling, so the plan reports no change. Everything else is left to
// the normal plan:
//
//   - a stage absent from the configuration stays null (one-off `+ timeouts`
//     right after `terraform import`, then stable after the first apply);
//   - a genuinely different duration (`15m` vs `20m`) produces the normal
//     in-place diff;
//   - a state without the block (for example right after `terraform import`)
//     is left untouched.
//
// Usage: assert `resource.ResourceWithModifyPlan` on the resource and call the
// helper from its ModifyPlan:
//
//	resp.Diagnostics.Append(fw.TimeoutsModifyPlan(ctx, req, resp)...)
//
// Create and Destroy plans (null prior state / null plan) are no-ops, so the
// helper is safe to call unconditionally. Resources without a `timeouts` block
// are also unaffected (the attribute is simply absent).
func TimeoutsModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) diag.Diagnostics {
	var diags diag.Diagnostics

	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return diags
	}

	state, stateDiags := readTimeoutsStage(ctx, req.State, path.Root("timeouts"))
	diags.Append(stateDiags...)
	if diags.HasError() || !state.known {
		return diags
	}

	config, configDiags := readTimeoutsStage(ctx, req.Config, path.Root("timeouts"))
	diags.Append(configDiags...)
	if diags.HasError() || !config.known {
		return diags
	}

	plan, planDiags := readTimeoutsStage(ctx, req.Plan, path.Root("timeouts"))
	diags.Append(planDiags...)
	if diags.HasError() || !plan.known {
		return diags
	}

	stateAttributes := state.value.Attributes()
	configAttributes := config.value.Attributes()
	planAttributes := plan.value.Attributes()

	if len(stateAttributes) == 0 || len(planAttributes) == 0 {
		return diags
	}

	written := false

	for name, planAttribute := range planAttributes {
		stateAttribute, ok := stateAttributes[name]
		if !ok || stateAttribute == nil || stateAttribute.IsNull() || stateAttribute.IsUnknown() {
			continue
		}

		configAttribute, ok := configAttributes[name]
		if !ok || configAttribute == nil || configAttribute.IsNull() || configAttribute.IsUnknown() {
			continue
		}

		stateString, ok := stateAttribute.(types.String)
		if !ok {
			continue
		}

		configString, ok := configAttribute.(types.String)
		if !ok {
			continue
		}

		configDuration, configErr := time.ParseDuration(configString.ValueString())
		stateDuration, stateErr := time.ParseDuration(stateString.ValueString())
		if configErr != nil || stateErr != nil || configDuration != stateDuration {
			continue
		}

		if planString, ok := planAttribute.(types.String); ok && planString.Equal(stateString) {
			continue
		}

		planAttributes[name] = stateString
		written = true
	}

	if !written {
		return diags
	}

	object, objectDiags := types.ObjectValue(plan.attrType, planAttributes)
	diags.Append(objectDiags...)
	if diags.HasError() {
		return diags
	}

	diags.Append(resp.Plan.SetAttribute(ctx, path.Root("timeouts"), resourcetimeouts.Value{Object: object})...)

	return diags
}

// timeoutsStageHolder is implemented by every tfsdk state / plan / config
// holder passed to a resource method.
type timeoutsStageHolder interface {
	GetAttribute(context.Context, path.Path, any) diag.Diagnostics
}

// readTimeoutsStage extracts the `timeouts` block from a state / plan / config
// holder. known is false when the holder does not declare the block (the
// resource has no timeouts block) or when it is null / unknown, in which case
// there is nothing to reconcile.
func readTimeoutsStage(ctx context.Context, holder timeoutsStageHolder, p path.Path) (timeoutsStageLocation, diag.Diagnostics) {
	location := timeoutsStageLocation{}

	var value resourcetimeouts.Value
	diags := holder.GetAttribute(ctx, p, &value)
	if diags.HasError() {
		return location, diags
	}

	if value.IsNull() || value.IsUnknown() {
		return location, diags
	}

	attrTypes := make(map[string]attr.Type)
	for name, attribute := range value.Attributes() {
		if attribute == nil {
			continue
		}

		attrTypes[name] = attribute.Type(ctx)
	}

	if len(attrTypes) == 0 {
		return location, diags
	}

	location.value = value
	location.attrType = attrTypes
	location.known = true

	return location, diags
}
