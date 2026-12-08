package cam

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
)

// camUserV2PasswordValidator reuses the SDKv2 argument validator
// tccommon.ValidateAsConfigPassword so `password_wo` accepts exactly the same
// password shape as the SDKv2 resource's `password`.
type camUserV2PasswordValidator struct{}

func (v camUserV2PasswordValidator) Description(_ context.Context) string {
	return "The password must be 8-16 characters long and contain at least two of: numbers, letters, special characters."
}

func (v camUserV2PasswordValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v camUserV2PasswordValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	_, errs := tccommon.ValidateAsConfigPassword(req.ConfigValue.ValueString(), req.Path.String())
	for _, err := range errs {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid password", err.Error())
	}
}

// camUserV2PasswordConflictValidator rejects a configuration that sets both the
// plaintext `password` and the write-only `password_wo`: they map to the same
// CAM field, and silently preferring one would be surprising.
//
// The check lives in a ConfigValidator rather than in ConflictsWith because a
// write-only attribute must stay Optional-only (no Computed, no Default), and
// expressing the conflict this way keeps the diagnostic on both attributes.
type camUserV2PasswordConflictValidator struct{}

func (v camUserV2PasswordConflictValidator) Description(_ context.Context) string {
	return "Confirms that password and password_wo are not configured at the same time."
}

func (v camUserV2PasswordConflictValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v camUserV2PasswordConflictValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var password, passwordWo types.String

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password"), &password)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password_wo"), &passwordWo)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Unknown values cannot be compared: the conflict is validated again on the
	// next plan once the value is known.
	if password.IsUnknown() || passwordWo.IsUnknown() {
		return
	}

	if !password.IsNull() && !passwordWo.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("password_wo"),
			"Conflicting configuration arguments",
			"\"password\": conflicts with password_wo. Use exactly one of them: `password` is persisted in "+
				"state, `password_wo` is not persisted and is the recommended channel for a secret manager.",
		)
	}
}

// camUserV2PasswordWoRotationRequested reports whether the practitioner asked for
// a password rotation by bumping password_wo_version.
//
// It is deliberately NOT a plain "plan != state" comparison:
//   - a null PREVIOUS value means no baseline has ever been recorded (the
//     resource was imported, or the state predates the counter). Terraform keeps
//     the configured value in the plan there, and re-sending the password would
//     trip the account's password-reuse rule or silently rewrite the same value
//     on the first apply after `terraform import`. Adopting the configured value
//     as the baseline is the only safe reading.
//   - an unknown planned value is unresolved, so nothing can be decided yet.
func camUserV2PasswordWoRotationRequested(plan, state types.Int64) bool {
	if state.IsNull() || state.IsUnknown() {
		return false
	}
	if plan.IsNull() || plan.IsUnknown() {
		return false
	}
	return !plan.Equal(state)
}
