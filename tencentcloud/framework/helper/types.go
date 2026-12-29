// Package helper is the shared utility package for resources/data sources
// on the terraform-plugin-framework side. It centralises common type
// conversions, retries, error normalisation and the timeouts block
// declaration so that individual resources do not re-implement them and
// drift apart in behaviour.
//
// The package lives next to the framework provider plumbing
// (`tencentcloud/framework/fw`) and is deliberately not placed under
// `internal/`, so that resources and data sources living in
// `tencentcloud/services/...` can import it as well. It is kept apart from the
// SDKv2-facing `tencentcloud/internal/helper` (which depends on many SDKv2
// types) so that neither symbols nor semantics can collide. The package depends
// only on framework standard types and the TencentCloud SDK error types.
package helper

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ListFromStrings builds a types.List of string elements from the given
// plain Go string slice (the common data-source output shape: a flat list
// of names/ids). An empty slice yields an EMPTY list (not null), matching
// the "empty result is a legitimate empty list" data-source semantics.
// Conversion diagnostics are appended to diags.
func ListFromStrings(ctx context.Context, values []string, diags *diag.Diagnostics) types.List {
	if values == nil {
		values = []string{}
	}

	list, listDiags := types.ListValueFrom(ctx, types.StringType, values)
	diags.Append(listDiags...)

	return list
}

// StringValueOrNull safely converts a Go string to the framework's
// types.String:
//   - An empty string is treated as "value not present on the business
//     side" and is returned as types.StringNull().
//   - A non-empty string is wrapped as types.StringValue.
//
// In a resource Read, the common "the API did not return this field"
// scenario should produce types.StringNull() rather than an empty value;
// otherwise the plan comparison generates noisy diffs against
// Optional+Computed fields. If the empty string is itself a legal business
// value, do not use this helper — construct types.StringValue("")
// directly.
func StringValueOrNull(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

// StringPointerValueOrNull converts a *string to types.String:
//   - A nil pointer returns types.StringNull().
//   - A non-nil pointer is preserved as types.StringValue("") even when the
//     pointee is the empty string, because the very presence of the pointer
//     means the API explicitly returned the field.
func StringPointerValueOrNull(p *string) types.String {
	if p == nil {
		return types.StringNull()
	}
	return types.StringValue(*p)
}

// Int64ValueOrNull converts an *int64 to types.Int64. Unlike the SDKv2
// world, in framework a 0 is often a legal value, so this helper only
// performs nil handling at the pointer level.
func Int64ValueOrNull(p *int64) types.Int64 {
	if p == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*p)
}

// Int64ValueFromUint safely converts the *uint64 fields commonly seen in
// the TencentCloud SDK to types.Int64.
//
// Note: when the source value exceeds math.MaxInt64 the conversion loses
// precision; however, business fields in TencentCloud (page size, quota,
// capacity, etc.) are not expected to surpass that ceiling for the
// foreseeable future, so this helper does not perform an overflow check.
// Callers must judge for themselves.
func Int64ValueFromUint(p *uint64) types.Int64 {
	if p == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*p))
}

// StringValueOrPrev returns the value reported by the cloud and, when the API
// omitted it (nil), falls back to the previous plan/state value.
//
// It is meant for attributes read back from a Describe API that the
// practitioner may configure (Required, or Optional+Computed): writing null for
// a configured value makes Terraform report "provider produced inconsistent
// result after apply". An unknown previous value becomes null, because state
// must never hold unknown values. Do not use it for attributes whose truthful
// refreshed value is null — call StringPointerValueOrNull for those.
func StringValueOrPrev(cloud *string, prev types.String) types.String {
	switch {
	case cloud != nil:
		return types.StringValue(*cloud)
	case !prev.IsNull() && !prev.IsUnknown():
		return prev
	default:
		return types.StringNull()
	}
}

// StringValueOrPrevEmptyAsNull is StringValueOrPrev for optional strings whose
// empty value means "unset": an empty cloud string is treated like a cloud
// omission (nil), so the state records null (or keeps a known non-empty
// previous value) instead of "". This keeps the state equal to a configuration
// that omits the attribute, which would otherwise plan `"" -> null` on every
// run.
func StringValueOrPrevEmptyAsNull(cloud *string, prev types.String) types.String {
	if cloud != nil && *cloud != "" {
		return types.StringValue(*cloud)
	}
	if !prev.IsNull() && !prev.IsUnknown() && prev.ValueString() != "" {
		return prev
	}
	return types.StringNull()
}

// Int64ValueOrPrev is StringValueOrPrev for the *int64 integer fields.
func Int64ValueOrPrev(cloud *int64, prev types.Int64) types.Int64 {
	switch {
	case cloud != nil:
		return types.Int64Value(*cloud)
	case !prev.IsNull() && !prev.IsUnknown():
		return prev
	default:
		return types.Int64Null()
	}
}

// Int64ValueFromUintOrPrev is Int64ValueOrPrev for the *uint64 integer fields
// that are common in the TencentCloud SDK.
func Int64ValueFromUintOrPrev(cloud *uint64, prev types.Int64) types.Int64 {
	switch {
	case cloud != nil:
		return types.Int64Value(int64(*cloud))
	case !prev.IsNull() && !prev.IsUnknown():
		return prev
	default:
		return types.Int64Null()
	}
}

// BoolValueOrPrev is StringValueOrPrev for *bool fields.
func BoolValueOrPrev(cloud *bool, prev types.Bool) types.Bool {
	switch {
	case cloud != nil:
		return types.BoolValue(*cloud)
	case !prev.IsNull() && !prev.IsUnknown():
		return prev
	default:
		return types.BoolNull()
	}
}

// BoolValueOrNull converts a *bool to types.Bool.
func BoolValueOrNull(p *bool) types.Bool {
	if p == nil {
		return types.BoolNull()
	}
	return types.BoolValue(*p)
}

// StringOrEmpty dereferences an optional string for diagnostics: nil yields
// the empty string.
func StringOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// StringPointerFromValue converts a types.String back to *string:
//   - Null/Unknown returns nil (which usually means "do not send this
//     field" when invoking the API).
//   - Otherwise it returns a pointer to the string value.
//
// SDK request structs use *string heavily to express "optional, omitted".
// This helper keeps Create/Update code paths concise.
func StringPointerFromValue(v types.String) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	s := v.ValueString()
	return &s
}

// Int64PointerFromValue converts a types.Int64 back to *int64.
func Int64PointerFromValue(v types.Int64) *int64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	n := v.ValueInt64()
	return &n
}

// Uint64PointerFromValue converts a types.Int64 back to the *uint64 that the
// TencentCloud SDK expects for unsigned integer fields.
//
// Every value that cannot be represented is reported as nil ("do not send this
// field") instead of being wrapped around:
//   - null/unknown: the practitioner did not set the field;
//   - negative: uint64 cannot represent it, and casting it would send a
//     meaningless number to the API.
func Uint64PointerFromValue(v types.Int64) *uint64 {
	if v.IsNull() || v.IsUnknown() || v.ValueInt64() < 0 {
		return nil
	}
	n := uint64(v.ValueInt64())
	return &n
}

// BoolPointerFromValue converts a types.Bool back to *bool.
func BoolPointerFromValue(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	b := v.ValueBool()
	return &b
}

// Float64PointerFromValue converts a types.Float64 back to *float64:
// null/unknown returns nil ("do not send this field").
func Float64PointerFromValue(v types.Float64) *float64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	f := v.ValueFloat64()
	return &f
}

// Float64ValueOrPrev is StringValueOrPrev for the *float64 fields: a
// cloud-omitted (nil) field keeps the previous plan/state value, and an
// unknown previous value becomes null. Use it for user-configurable
// attributes; for Computed-only attributes use the native
// types.Float64PointerValue, which records the truthful value including null.
func Float64ValueOrPrev(cloud *float64, prev types.Float64) types.Float64 {
	switch {
	case cloud != nil:
		return types.Float64Value(*cloud)
	case !prev.IsNull() && !prev.IsUnknown():
		return prev
	default:
		return types.Float64Null()
	}
}
