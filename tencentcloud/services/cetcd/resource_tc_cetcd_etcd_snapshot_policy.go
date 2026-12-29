package cetcd

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &CetcdEtcdSnapshotPolicyResource{}
	_ resource.ResourceWithImportState = &CetcdEtcdSnapshotPolicyResource{}
)

// NewCetcdEtcdSnapshotPolicyResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewCetcdEtcdSnapshotPolicyResource() resource.Resource {
	return &CetcdEtcdSnapshotPolicyResource{}
}

// CetcdEtcdSnapshotPolicyResource implements resource.Resource for
// tencentcloud_cetcd_etcd_snapshot_policy.
type CetcdEtcdSnapshotPolicyResource struct {
	fw.ResourceWithConfigure
}

// CetcdEtcdSnapshotPolicyResourceModel maps the schema attributes; each
// attribute appears exactly once.
type CetcdEtcdSnapshotPolicyResourceModel struct {
	Id                 types.String `tfsdk:"id"`
	InstanceId         types.String `tfsdk:"instance_id"`
	SnapshotPolicyName types.String `tfsdk:"snapshot_policy_name"`
	BackupSettings     types.Object `tfsdk:"backup_settings"`
}

// CetcdEtcdSnapshotPolicyBackupSettingsModel maps the backup_settings object.
type CetcdEtcdSnapshotPolicyBackupSettingsModel struct {
	BackupInterval types.Int64  `tfsdk:"backup_interval"`
	MaxBackupCount types.Int64  `tfsdk:"max_backup_count"`
	User           types.String `tfsdk:"user"`
	Password       types.String `tfsdk:"password"`
	CosBucketName  types.String `tfsdk:"cos_bucket_name"`
}

// CetcdEtcdSnapshotPolicyBackupSettingsAttrTypes returns the attribute types
// of the backup_settings object. It is shared by every conversion so the
// schema-facing shape never drifts, and it is exported so the external test
// package can build the same object value.
func CetcdEtcdSnapshotPolicyBackupSettingsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"backup_interval":  types.Int64Type,
		"max_backup_count": types.Int64Type,
		"user":             types.StringType,
		"password":         types.StringType,
		"cos_bucket_name":  types.StringType,
	}
}

func (r *CetcdEtcdSnapshotPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cetcd_etcd_snapshot_policy"
}

func (r *CetcdEtcdSnapshotPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage an etcd snapshot policy.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource, in the format of `instance_id#snapshot_policy_name`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// Locator segment 1 of the composite id: the modify and delete
			// APIs only carry it as addressing context, so a change means a
			// different resource (conventions section 2 rule 9).
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "etcd instance ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// Locator segment 2 of the composite id: the modify API carries it
			// as addressing context only (the policy is modified in place under
			// its name), so renaming the policy means a new resource.
			"snapshot_policy_name": schema.StringAttribute{
				Required:    true,
				Description: "Snapshot policy name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// The configuration body as a SingleNestedAttribute. It is
			// covered by the modify API, so no replace modifier is set.
			"backup_settings": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Backup settings.",
				Attributes: map[string]schema.Attribute{
					"backup_interval": schema.Int64Attribute{
						Required:    true,
						Description: "Backup interval (s). Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"max_backup_count": schema.Int64Attribute{
						Required:    true,
						Description: "Maximum number of backups. Note: This field may return null, indicating that no valid values can be obtained.",
					},
					"user": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Username. Note: This field may return null, indicating that no valid values can be obtained.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},
					"password": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Sensitive:   true,
						Description: "Password. Note: This field may return null, indicating that no valid values can be obtained.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},
					"cos_bucket_name": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "COS bucket name. Note: This field may return null, indicating that no valid values can be obtained.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},
				},
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *CetcdEtcdSnapshotPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CetcdEtcdSnapshotPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createEtcdSnapshotPolicyRequest := cetcdv20220325.NewCreateEtcdSnapshotPolicyRequest()
	createEtcdSnapshotPolicyRequest.InstanceId = fwHelper.StringPointerFromValue(plan.InstanceId)
	createEtcdSnapshotPolicyRequest.SnapshotPolicyName = fwHelper.StringPointerFromValue(plan.SnapshotPolicyName)
	createEtcdSnapshotPolicyRequest.BackupSettings = expandCetcdEtcdSnapshotPolicyBackupSettings(ctx, plan.BackupSettings, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCetcdService(r.Client())

	if err := service.CreateEtcdSnapshotPolicy(ctx, createEtcdSnapshotPolicyRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error creating etcd snapshot policy",
			fmt.Sprintf("CreateEtcdSnapshotPolicy failed: %v", err),
		)

		return
	}

	// The create API returns only a request id: the identity is the
	// composite of the two locator inputs, parent first.
	policyId := fwHelper.IdFormat(plan.InstanceId.ValueString(), plan.SnapshotPolicyName.ValueString())
	if policyId == "" {
		resp.Diagnostics.AddError(
			"Error creating etcd snapshot policy",
			"CreateEtcdSnapshotPolicy returned an empty snapshot policy id.",
		)

		return
	}

	plan.Id = types.StringValue(policyId)

	// Computed leaves are unknown at this point and a state cannot hold
	// unknown values. Two copies: `plan` is normalized (unknown -> null) and
	// persisted below ONLY to leave a destroyable resource in state on a
	// partial failure; the final state is written from `planned` after the
	// read-back fills the unknowns.
	planned := plan
	normalizeCetcdEtcdSnapshotPolicyComputedUnknowns(ctx, &plan)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item := readCetcdEtcdSnapshotPolicy(ctx, service, &planned, "after create", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	applyCetcdEtcdSnapshotPolicyReadBack(ctx, &planned, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *CetcdEtcdSnapshotPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CetcdEtcdSnapshotPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId, policyName, ok := parseCetcdEtcdSnapshotPolicyId(ctx, state.Id.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}

	describeEtcdSnapshotPoliciesRequest := cetcdv20220325.NewDescribeEtcdSnapshotPoliciesRequest()
	describeEtcdSnapshotPoliciesRequest.InstanceId = fwHelper.String(instanceId)

	service := NewCetcdService(r.Client())

	snapshotPolicies, err := service.DescribeEtcdSnapshotPolicies(ctx, describeEtcdSnapshotPoliciesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading etcd snapshot policy", err.Error())
		return
	}

	item := findCetcdEtcdSnapshotPolicy(snapshotPolicies, policyName)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The judgement stays INLINE in Read and is
	// followed by an immediate return.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("etcd snapshot policy %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	refreshCetcdEtcdSnapshotPolicyModel(ctx, &state, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *CetcdEtcdSnapshotPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CetcdEtcdSnapshotPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CetcdEtcdSnapshotPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId, policyName, ok := parseCetcdEtcdSnapshotPolicyId(ctx, state.Id.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}

	service := NewCetcdService(r.Client())

	// The modify API covers backup_settings only. A planned UNKNOWN value is
	// NOT a change, so the call is guarded with both checks.
	if !plan.BackupSettings.Equal(state.BackupSettings) && !plan.BackupSettings.IsUnknown() {
		modifyEtcdSnapshotPolicyRequest := cetcdv20220325.NewModifyEtcdSnapshotPolicyRequest()
		modifyEtcdSnapshotPolicyRequest.InstanceId = fwHelper.String(instanceId)
		modifyEtcdSnapshotPolicyRequest.SnapshotPolicyName = fwHelper.String(policyName)
		modifyEtcdSnapshotPolicyRequest.BackupSettings = expandCetcdEtcdSnapshotPolicyBackupSettings(ctx, plan.BackupSettings, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyEtcdSnapshotPolicy(ctx, modifyEtcdSnapshotPolicyRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating etcd snapshot policy",
				fmt.Sprintf("ModifyEtcdSnapshotPolicy failed: %v", err),
			)

			return
		}
	}

	plan.Id = state.Id

	item := readCetcdEtcdSnapshotPolicy(ctx, service, &plan, "after update", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	applyCetcdEtcdSnapshotPolicyReadBack(ctx, &plan, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *CetcdEtcdSnapshotPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CetcdEtcdSnapshotPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId, policyName, ok := parseCetcdEtcdSnapshotPolicyId(ctx, state.Id.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}

	deleteEtcdSnapshotPolicyRequest := cetcdv20220325.NewDeleteEtcdSnapshotPolicyRequest()
	deleteEtcdSnapshotPolicyRequest.InstanceId = fwHelper.String(instanceId)
	deleteEtcdSnapshotPolicyRequest.SnapshotPolicyName = fwHelper.String(policyName)

	service := NewCetcdService(r.Client())

	if err := service.DeleteEtcdSnapshotPolicy(ctx, deleteEtcdSnapshotPolicyRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting etcd snapshot policy",
			fmt.Sprintf("DeleteEtcdSnapshotPolicy failed: %v", err),
		)

		return
	}
}

// ImportState supports `terraform import` with the composite id
// `instance_id#snapshot_policy_name`.
func (r *CetcdEtcdSnapshotPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid resource id", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("instance_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("snapshot_policy_name"), parts[1])...)
}

// parseCetcdEtcdSnapshotPolicyId splits the composite state id into the
// instance id and the snapshot policy name.
func parseCetcdEtcdSnapshotPolicyId(ctx context.Context, id string, diags *diag.Diagnostics) (instanceId string, policyName string, ok bool) {
	parts, err := fwHelper.IdParseErr(id, 2)
	if err != nil {
		diags.AddError("Invalid resource id", fmt.Sprintf("etcd snapshot policy id must be in the format `instance_id#snapshot_policy_name`: %v", err))
		return "", "", false
	}

	return parts[0], parts[1], true
}

// readCetcdEtcdSnapshotPolicy describes the policies of the instance named by
// the model and picks this resource's own item. The model is used for the
// instance locator only; its attributes are not modified.
func readCetcdEtcdSnapshotPolicy(ctx context.Context, service CetcdService, m *CetcdEtcdSnapshotPolicyResourceModel, stage string, diags *diag.Diagnostics) *cetcdv20220325.EtcdSnapshotPolicy {
	instanceId, policyName, ok := parseCetcdEtcdSnapshotPolicyId(ctx, m.Id.ValueString(), diags)
	if !ok {
		return nil
	}

	describeEtcdSnapshotPoliciesRequest := cetcdv20220325.NewDescribeEtcdSnapshotPoliciesRequest()
	describeEtcdSnapshotPoliciesRequest.InstanceId = fwHelper.String(instanceId)

	snapshotPolicies, err := service.DescribeEtcdSnapshotPolicies(ctx, describeEtcdSnapshotPoliciesRequest)
	if err != nil {
		diags.AddError(fmt.Sprintf("Error reading etcd snapshot policy %s", stage), err.Error())
		return nil
	}

	item := findCetcdEtcdSnapshotPolicy(snapshotPolicies, policyName)
	if item == nil {
		diags.AddError(
			fmt.Sprintf("etcd snapshot policy not readable %s", stage),
			fmt.Sprintf("etcd snapshot policy %s was written but cannot be read back", m.Id.ValueString()),
		)
	}

	return item
}

// expandCetcdEtcdSnapshotPolicyBackupSettings converts the backup_settings
// object into the SDK request struct. Write-direction conversions go through
// the fwHelper.*PointerFromValue family: null/unknown yields nil ("do not send
// this field").
func expandCetcdEtcdSnapshotPolicyBackupSettings(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cetcdv20220325.EtcdBackupSettings {
	backupSettings := &cetcdv20220325.EtcdBackupSettings{}
	if value.IsNull() || value.IsUnknown() {
		return backupSettings
	}

	var model CetcdEtcdSnapshotPolicyBackupSettingsModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	backupSettings.BackupInterval = fwHelper.Int64PointerFromValue(model.BackupInterval)
	backupSettings.MaxBackupCount = fwHelper.Int64PointerFromValue(model.MaxBackupCount)
	backupSettings.User = fwHelper.StringPointerFromValue(model.User)
	backupSettings.Password = fwHelper.StringPointerFromValue(model.Password)
	backupSettings.CosBucketName = fwHelper.StringPointerFromValue(model.CosBucketName)

	return backupSettings
}

// refreshCetcdEtcdSnapshotPolicyModel copies cloud-owned fields into the
// model for READ (refresh / import): the cloud truth is recorded, drift
// becomes visible. It is NEVER called from the apply path.
func refreshCetcdEtcdSnapshotPolicyModel(ctx context.Context, m *CetcdEtcdSnapshotPolicyResourceModel, item *cetcdv20220325.EtcdSnapshotPolicy, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	// The two locators are Required + RequiresReplace and are never refreshed
	// by Read (a cloud value in state would replace the resource on every
	// plan). Only the configuration body is refreshed.
	m.BackupSettings = flattenCetcdEtcdSnapshotPolicyBackupSettingsFromCloud(ctx, item.BackupSettings, m.BackupSettings, diags)
}

// flattenCetcdEtcdSnapshotPolicyBackupSettingsFromCloud converts the
// cloud-side backup settings into the backup_settings object for READ. There
// is no plan-consistency constraint here: the cloud truth is recorded,
// keeping the previously configured value when the cloud omits a field.
func flattenCetcdEtcdSnapshotPolicyBackupSettingsFromCloud(ctx context.Context, settings *cetcdv20220325.EtcdBackupSettings, prev types.Object, diags *diag.Diagnostics) types.Object {
	var previous CetcdEtcdSnapshotPolicyBackupSettingsModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &previous, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(CetcdEtcdSnapshotPolicyBackupSettingsAttrTypes())
		}
	} else {
		previous = CetcdEtcdSnapshotPolicyBackupSettingsModel{
			BackupInterval: types.Int64Null(),
			MaxBackupCount: types.Int64Null(),
			User:           types.StringNull(),
			Password:       types.StringNull(),
			CosBucketName:  types.StringNull(),
		}
	}

	// The cloud may answer without a settings object at all: every field is
	// then "omitted", so the previously configured values are kept. The nil
	// guard MUST precede every field dereference below.
	if settings == nil {
		settings = &cetcdv20220325.EtcdBackupSettings{}
	}

	merged := CetcdEtcdSnapshotPolicyBackupSettingsModel{
		BackupInterval: fwHelper.Int64ValueOrPrev(settings.BackupInterval, previous.BackupInterval),
		MaxBackupCount: fwHelper.Int64ValueOrPrev(settings.MaxBackupCount, previous.MaxBackupCount),
		User:           fwHelper.StringValueOrPrev(settings.User, previous.User),
		Password:       fwHelper.StringValueOrPrev(settings.Password, previous.Password),
		CosBucketName:  fwHelper.StringValueOrPrev(settings.CosBucketName, previous.CosBucketName),
	}

	result, objectDiags := types.ObjectValueFrom(ctx, CetcdEtcdSnapshotPolicyBackupSettingsAttrTypes(), merged)
	diags.Append(objectDiags...)

	return result
}

// applyCetcdEtcdSnapshotPolicyReadBack merges the post-write read-back into
// the PLANNED model for Create and Update. Terraform core requires the final
// state to equal the plan wherever the plan was KNOWN, so:
//   - a KNOWN planned value (user-set) stays VERBATIM;
//   - an UNKNOWN planned value (an Optional+Computed leaf omitted from the
//     configuration) adopts the cloud value, and is always resolved to a
//     known value or null.
func applyCetcdEtcdSnapshotPolicyReadBack(ctx context.Context, m *CetcdEtcdSnapshotPolicyResourceModel, item *cetcdv20220325.EtcdSnapshotPolicy, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.BackupSettings.IsNull() || m.BackupSettings.IsUnknown() {
		return
	}

	var planned CetcdEtcdSnapshotPolicyBackupSettingsModel
	diags.Append(m.BackupSettings.As(ctx, &planned, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return
	}

	if settings := item.BackupSettings; settings != nil {
		if planned.User.IsUnknown() {
			planned.User = fwHelper.StringPointerValueOrNull(settings.User)
		}

		if planned.Password.IsUnknown() {
			planned.Password = fwHelper.StringPointerValueOrNull(settings.Password)
		}

		if planned.CosBucketName.IsUnknown() {
			planned.CosBucketName = fwHelper.StringPointerValueOrNull(settings.CosBucketName)
		}
	}

	// An unknown leaf whose cloud value is still missing normalizes to null.
	if planned.User.IsUnknown() {
		planned.User = types.StringNull()
	}

	if planned.Password.IsUnknown() {
		planned.Password = types.StringNull()
	}

	if planned.CosBucketName.IsUnknown() {
		planned.CosBucketName = types.StringNull()
	}

	result, objectDiags := types.ObjectValueFrom(ctx, CetcdEtcdSnapshotPolicyBackupSettingsAttrTypes(), planned)
	diags.Append(objectDiags...)
	m.BackupSettings = result
}

// normalizeCetcdEtcdSnapshotPolicyComputedUnknowns rewrites unknown computed
// leaves to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeCetcdEtcdSnapshotPolicyComputedUnknowns(ctx context.Context, m *CetcdEtcdSnapshotPolicyResourceModel) {
	if m.BackupSettings.IsNull() || m.BackupSettings.IsUnknown() {
		return
	}

	var model CetcdEtcdSnapshotPolicyBackupSettingsModel
	var diags diag.Diagnostics
	// The object shape is a pure normalized copy of a plan the framework has
	// already validated against the schema, so conversion errors are not
	// expected here; a failure leaves the plan untouched.
	diags.Append(m.BackupSettings.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return
	}

	if model.User.IsUnknown() {
		model.User = types.StringNull()
	}

	if model.Password.IsUnknown() {
		model.Password = types.StringNull()
	}

	if model.CosBucketName.IsUnknown() {
		model.CosBucketName = types.StringNull()
	}

	result, objectDiags := types.ObjectValueFrom(ctx, CetcdEtcdSnapshotPolicyBackupSettingsAttrTypes(), model)
	if objectDiags.HasError() {
		return
	}

	m.BackupSettings = result
}

// findCetcdEtcdSnapshotPolicy picks this resource's own item from a describe
// list: the describe API returns every policy of the instance and cannot
// query a single policy directly.
func findCetcdEtcdSnapshotPolicy(snapshotPolicies []*cetcdv20220325.EtcdSnapshotPolicy, policyName string) *cetcdv20220325.EtcdSnapshotPolicy {
	for _, p := range snapshotPolicies {
		if p != nil && p.Name != nil && *p.Name == policyName {
			return p
		}
	}

	return nil
}
