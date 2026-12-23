package alb

import (
	"context"
	"fmt"
	"strconv"
	"time"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &AlbTargetGroupTargetResource{}
	_ resource.ResourceWithImportState = &AlbTargetGroupTargetResource{}
	_ resource.ResourceWithModifyPlan  = &AlbTargetGroupTargetResource{}
)

// defaultAlbTargetGroupTargetAsyncTimeout is the built-in maximum duration to
// wait for an asynchronous target group target task when the user does not
// override it through the `timeouts` block, e.g. `timeouts { create = "20m" }`.
const defaultAlbTargetGroupTargetAsyncTimeout = 15 * time.Minute

// NewAlbTargetGroupTargetResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewAlbTargetGroupTargetResource() resource.Resource {
	return &AlbTargetGroupTargetResource{}
}

// AlbTargetGroupTargetResource implements resource.Resource for
// tencentcloud_alb_target_group_target, a single backend service bound to an
// ALB target group.
//
// Every target group target write API (add / modify / remove) is asynchronous
// and returns no task id: the completion is awaited by polling DescribeAsyncJobs
// with the RequestId answered by the write call.
type AlbTargetGroupTargetResource struct {
	fw.ResourceWithConfigure
}

// AlbTargetGroupTargetResourceModel maps the schema attributes; each attribute
// appears exactly once.
type AlbTargetGroupTargetResourceModel struct {
	Id            types.String           `tfsdk:"id"`
	Timeouts      resourcetimeouts.Value `tfsdk:"timeouts"`
	TargetGroupId types.String           `tfsdk:"target_group_id"`
	TargetIp      types.String           `tfsdk:"target_ip"`
	Port          types.Int64            `tfsdk:"port"`
	Weight        types.Int64            `tfsdk:"weight"`
}

func (r *AlbTargetGroupTargetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_alb_target_group_target"
}

func (r *AlbTargetGroupTargetResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a backend service bound to an ALB target group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource. The value is formatted as `<target_group_id>#<target_ip>#<port>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"target_group_id": schema.StringAttribute{
				Required:    true,
				Description: "Target group ID. The format is `lbtg-` followed by 8 alphanumeric characters.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"target_ip": schema.StringAttribute{
				Required:    true,
				Description: "Backend service IP. At least one of **TargetIp** and **TargetId** is required. - When the server group is of the **Instance** type, this parameter is the primary or secondary private IP of **Eni**.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"port": schema.Int64Attribute{
				Required:    true,
				Description: "Port used by the real server. Value range: **1-65535**. >When the **targetType** value of the target group is **Instance**, this parameter is required.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"weight": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Weight of the backend service. Value range: **0-100**. Default value: **10**. If the weight is set to **0**, no request will be forwarded to this backend service.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": albTargetGroupTargetTimeoutsBlock(ctx),
		},
	}
}

// albTargetGroupTargetTimeoutsBlock builds the `timeouts` block from the
// official terraform-plugin-framework-timeouts module. Every target group
// target write API is asynchronous, so the create, update and delete stages
// are all configurable.
//
// The stage attributes are Optional+Computed: `terraform import` has no
// configuration to read from, so the imported state is seeded with the
// documented default (see albTargetGroupTargetDefaultTimeouts). Making the
// attributes computed lets a configuration that only spells out a subset of
// the stages keep the seeded/prior values for the omitted stages instead of
// planning them back to null, so a plan right after import converges instead
// of reporting a one-off `~ timeouts` update.
func albTargetGroupTargetTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Update:            true,
		Delete:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous creation task. Default is `15m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous update task. Default is `15m`.",
		DeleteDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `20m`. It limits how long to wait for the asynchronous deletion task. Default is `15m`.",
	})

	nested, ok := block.(schema.SingleNestedBlock)
	if !ok {
		return block
	}

	nested.Description = "The timeouts block allows you to specify the timeout for the create/update/delete operations."

	attributes := make(map[string]schema.Attribute, len(nested.Attributes))
	for name, attribute := range nested.Attributes {
		stage, ok := attribute.(schema.StringAttribute)
		if !ok {
			attributes[name] = attribute
			continue
		}

		stage.Computed = true
		attributes[name] = stage
	}

	nested.Attributes = attributes

	return nested
}

// albTargetGroupTargetTimeoutsAttrTypes mirrors the attribute types of the
// `timeouts` block declared by the resource schema.
func albTargetGroupTargetTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
}

// albTargetGroupTargetDefaultTimeouts builds the `timeouts` value seeded into
// the state by ImportState: the documented default of every stage.
func albTargetGroupTargetDefaultTimeouts() resourcetimeouts.Value {
	defaultTimeout := defaultAlbTargetGroupTargetAsyncTimeout.String()

	return resourcetimeouts.Value{Object: types.ObjectValueMust(
		albTargetGroupTargetTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue(defaultTimeout),
			"update": types.StringValue(defaultTimeout),
			"delete": types.StringValue(defaultTimeout),
		},
	)}
}

// ModifyPlan normalizes the `timeouts` plan by duration semantics rather than
// by literal string comparison:
//
//   - a stage omitted from the configuration block is planned unknown
//     (Optional+Computed) and keeps the prior state value, so the state seeded
//     by import (or the value chosen by the previous apply) is not re-planned;
//   - a stage whose configured duration parses to the same value as the prior
//     state (e.g. `15m` vs `15m0s` vs `900s`) keeps the prior state spelling, so
//     no spurious `~ timeouts` diff is shown.
func (r *AlbTargetGroupTargetResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var state AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var plan AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var config AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.Timeouts.IsNull() || state.Timeouts.IsUnknown() || config.Timeouts.IsNull() || config.Timeouts.IsUnknown() {
		return
	}

	if plan.Timeouts.IsNull() || plan.Timeouts.IsUnknown() {
		return
	}

	stateAttributes := state.Timeouts.Attributes()
	configAttributes := config.Timeouts.Attributes()
	planAttributes := plan.Timeouts.Attributes()

	changed := false

	for name, planAttribute := range planAttributes {
		planString, ok := planAttribute.(types.String)
		if !ok {
			continue
		}

		stateString, ok := stateAttributes[name].(types.String)
		if !ok || stateString.IsNull() || stateString.IsUnknown() {
			continue
		}

		configString, ok := configAttributes[name].(types.String)
		if !ok {
			continue
		}

		if configString.IsNull() && planString.IsUnknown() {
			planAttributes[name] = stateString
			changed = true

			continue
		}

		if configString.IsNull() || configString.IsUnknown() {
			continue
		}

		configDuration, configErr := time.ParseDuration(configString.ValueString())
		stateDuration, stateErr := time.ParseDuration(stateString.ValueString())

		if configErr != nil || stateErr != nil || configDuration != stateDuration {
			continue
		}

		if !planString.Equal(stateString) {
			planAttributes[name] = stateString
			changed = true
		}
	}

	if !changed {
		return
	}

	plan.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(albTargetGroupTargetTimeoutsAttrTypes(), planAttributes)}
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

// Create handles `terraform apply` for new resources.
//
// The codegen input names the composite id `TargetGroupId#TargetId#Port`, but
// every v20251030 target write API (add / modify / remove) addresses a backend
// service by TargetIp + Port only, and TargetId may be empty for Ip-type
// target groups, so the second id segment is the TargetIp the target was
// registered with. Read still matches either TargetIp or TargetId so an
// import with the instance id keeps working.
//
// TODO(human): confirm with the ALB product team whether TargetId should be
// preferred as the second id segment for Instance-type target groups.
func (r *AlbTargetGroupTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultAlbTargetGroupTargetAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	addTargetsToTargetGroupRequest := albv20251030.NewAddTargetsToTargetGroupRequest()
	addTargetsToTargetGroupRequest.TargetGroupId = fwHelper.StringPointerFromValue(plan.TargetGroupId)
	addTargetsToTargetGroupRequest.Targets = []*albv20251030.TargetToAdd{
		{
			Port:     fwHelper.Uint64PointerFromValue(plan.Port),
			TargetIp: fwHelper.StringPointerFromValue(plan.TargetIp),
			Weight:   fwHelper.Uint64PointerFromValue(plan.Weight),
		},
	}

	service := NewAlbService(r.Client())

	// The write APIs are asynchronous and answer with their RequestId only:
	// that id is the key the DescribeAsyncJobs polling takes.
	requestId, err := service.AddTargetsToTargetGroup(ctx, addTargetsToTargetGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating ALB target group target",
			fmt.Sprintf("AddTargetsToTargetGroup failed: %v", err),
		)

		return
	}

	if requestId == "" {
		resp.Diagnostics.AddError(
			"Error creating ALB target group target",
			"AddTargetsToTargetGroup returned an empty request id, the asynchronous task cannot be tracked.",
		)

		return
	}

	// TODO(human): the second id segment is the TargetIp the target was
	// registered with (see the comment above this method); TargetId may be
	// empty for Ip-type target groups so it cannot key the composite id.
	plan.Id = types.StringValue(fwHelper.IdFormat(plan.TargetGroupId.ValueString(), plan.TargetIp.ValueString(), strconv.FormatInt(plan.Port.ValueInt64(), 10)))

	// Persist the identity before waiting so a failed or timed-out wait still
	// leaves a destroyable target in state. The persisted copy has its unknown
	// computed values normalized to null (state can never hold an unknown); the
	// plan itself keeps them unknown so the read-back below can adopt the cloud
	// answer for exactly those attributes.
	persisted := plan
	normalizeAlbTargetGroupTargetComputedUnknowns(&persisted)
	resolveAlbTargetGroupTargetTimeouts(&persisted)

	resp.Diagnostics.Append(resp.State.Set(ctx, &persisted)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitAlbAsyncJobResult(ctx, requestId, timeout, &albTargetGroupTargetJobCheck{
		TargetGroupId: plan.TargetGroupId.ValueString(),
		TargetKey:     plan.TargetIp.ValueString(),
		Port:          uint64(plan.Port.ValueInt64()),
		ExpectExists:  true,
	}); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB target group target creation",
			fmt.Sprintf("target group target task wait failed: %v", err),
		)

		return
	}

	item, err := albTargetGroupTargetReadBack(ctx, service, plan.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB target group target after create", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"ALB target group target not readable after create",
			fmt.Sprintf("target %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	applyAlbTargetGroupTargetCloudValues(&plan, item)
	resolveAlbTargetGroupTargetTimeouts(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// resolveAlbTargetGroupTargetTimeouts fills the unknown timeouts stages of a
// model about to be persisted with the documented default. The timeouts stage
// attributes are Optional+Computed, so a stage omitted from the configuration
// is planned unknown; state can never hold an unknown value, so the default
// that the resource actually applied (see defaultAlbTargetGroupTargetAsyncTimeout)
// is recorded instead.
func resolveAlbTargetGroupTargetTimeouts(m *AlbTargetGroupTargetResourceModel) {
	if m.Timeouts.IsNull() || m.Timeouts.IsUnknown() {
		return
	}

	attributes := m.Timeouts.Attributes()
	if len(attributes) == 0 {
		return
	}

	changed := false

	for name, value := range attributes {
		if !value.IsUnknown() {
			continue
		}

		attributes[name] = types.StringValue(defaultAlbTargetGroupTargetAsyncTimeout.String())
		changed = true
	}

	if !changed {
		return
	}

	if object, diags := types.ObjectValue(albTargetGroupTargetTimeoutsAttrTypes(), attributes); !diags.HasError() {
		m.Timeouts = resourcetimeouts.Value{Object: object}
	}
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *AlbTargetGroupTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts, err := fwHelper.IdParseErr(state.Id.ValueString(), 3)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid ALB target group target id",
			fmt.Sprintf("target group target id must be in the format `target_group_id#target_ip#port`: %v", err),
		)

		return
	}

	item, err := albTargetGroupTargetReadBack(ctx, NewAlbService(r.Client()), state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB target group target", err.Error())
		return
	}

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation. The judgement stays INLINE in Read.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("ALB target group target %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshAlbTargetGroupTargetModel(&state, parts[0], item)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. Only the weight of a bound target can
// be modified in place; the addressing attributes carry RequiresReplace.
func (r *AlbTargetGroupTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewAlbService(r.Client())

	// A planned UNKNOWN value is NOT a change: the framework marks a
	// config-omitted Optional+Computed weight unknown whenever the plan
	// changes, and unknown never Equal()s the known prior state.
	weightChanged := !plan.Weight.IsUnknown() && !plan.Weight.Equal(state.Weight)
	if weightChanged {
		timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultAlbTargetGroupTargetAsyncTimeout)
		resp.Diagnostics.Append(timeoutDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		modifyTargetsInTargetGroupRequest := albv20251030.NewModifyTargetsInTargetGroupRequest()
		modifyTargetsInTargetGroupRequest.TargetGroupId = fwHelper.StringPointerFromValue(plan.TargetGroupId)
		modifyTargetsInTargetGroupRequest.Targets = []*albv20251030.TargetToModify{
			{
				Port:     fwHelper.Uint64PointerFromValue(plan.Port),
				TargetIp: fwHelper.StringPointerFromValue(plan.TargetIp),
				Weight:   fwHelper.Uint64PointerFromValue(plan.Weight),
			},
		}

		requestId, err := service.ModifyTargetsInTargetGroup(ctx, modifyTargetsInTargetGroupRequest)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error updating ALB target group target",
				fmt.Sprintf("ModifyTargetsInTargetGroup failed: %v", err),
			)

			return
		}

		if err := service.WaitAlbAsyncJobResult(ctx, requestId, timeout, &albTargetGroupTargetJobCheck{
			TargetGroupId: plan.TargetGroupId.ValueString(),
			TargetKey:     plan.TargetIp.ValueString(),
			Port:          uint64(plan.Port.ValueInt64()),
			ExpectExists:  true,
			ExpectWeight:  fwHelper.Uint64PointerFromValue(plan.Weight),
		}); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for ALB target group target update",
				fmt.Sprintf("target group target task wait failed: %v", err),
			)

			return
		}
	}

	// The read-back always runs, so the state carries the cloud weight even
	// for a timeouts-only plan change.
	item, err := albTargetGroupTargetReadBack(ctx, service, state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading ALB target group target after update", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"ALB target group target not readable after update",
			fmt.Sprintf("target %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	plan.Id = state.Id
	applyAlbTargetGroupTargetCloudValues(&plan, item)
	resolveAlbTargetGroupTargetTimeouts(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *AlbTargetGroupTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AlbTargetGroupTargetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	timeout, timeoutDiags := state.Timeouts.Delete(ctx, defaultAlbTargetGroupTargetAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	removeTargetsFromTargetGroupRequest := albv20251030.NewRemoveTargetsFromTargetGroupRequest()
	removeTargetsFromTargetGroupRequest.TargetGroupId = fwHelper.StringPointerFromValue(state.TargetGroupId)
	removeTargetsFromTargetGroupRequest.Targets = []*albv20251030.TargetToRemove{
		{
			Port:     fwHelper.Uint64PointerFromValue(state.Port),
			TargetIp: fwHelper.StringPointerFromValue(state.TargetIp),
		},
	}

	service := NewAlbService(r.Client())

	requestId, err := service.RemoveTargetsFromTargetGroup(ctx, removeTargetsFromTargetGroupRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error deleting ALB target group target",
			fmt.Sprintf("RemoveTargetsFromTargetGroup failed: %v", err),
		)

		return
	}

	if err := service.WaitAlbAsyncJobResult(ctx, requestId, timeout, &albTargetGroupTargetJobCheck{
		TargetGroupId: state.TargetGroupId.ValueString(),
		TargetKey:     state.TargetIp.ValueString(),
		Port:          uint64(state.Port.ValueInt64()),
		ExpectExists:  false,
	}); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for ALB target group target deletion",
			fmt.Sprintf("target group target task wait failed: %v", err),
		)

		return
	}
}

// ImportState splits the composite id `<target_group_id>#<target_ip>#<port>`
// and seeds every segment attribute. The second segment is the TargetIp the
// target was registered with; a TargetId works as well because Read matches
// either one.
func (r *AlbTargetGroupTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := fwHelper.IdParseErr(req.ID, 3)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid ALB target group target id",
			fmt.Sprintf("target group target id must be in the format `target_group_id#target_ip#port`: %v", err),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("target_group_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("target_ip"), parts[1])...)

	port, convErr := strconv.ParseInt(parts[2], 10, 64)
	if convErr != nil {
		resp.Diagnostics.AddError(
			"Invalid ALB target group target id",
			fmt.Sprintf("the port segment %q is not a valid integer: %v", parts[2], convErr),
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("port"), port)...)

	// Seed the timeouts block with the documented defaults: `terraform import`
	// has no configuration to read from, and leaving the block null makes the
	// first plan after import report a one-off `~ timeouts` update against a
	// configuration that declares the block. The block attributes are
	// Optional+Computed, so a configured stage overrides the seeded value while
	// an omitted one keeps it (no diff).
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("timeouts"), albTargetGroupTargetDefaultTimeouts())...)
}

// albTargetGroupTargetReadBack describes the target group of the given id and
// picks the target the id addresses. It returns nil (with no error) when the
// target is confirmed absent, so the CREATE-side read-back distinguishes it
// with an explicit error while Read treats it as not-found.
func albTargetGroupTargetReadBack(ctx context.Context, service AlbService, id string) (*albv20251030.TargetOutput, error) {
	parts, err := fwHelper.IdParseErr(id, 3)
	if err != nil {
		return nil, err
	}

	describeTargetGroupTargetsRequest := albv20251030.NewDescribeTargetGroupTargetsRequest()
	describeTargetGroupTargetsRequest.TargetGroupId = fwHelper.String(parts[0])

	targets, err := service.DescribeTargetGroupTargets(ctx, describeTargetGroupTargetsRequest)
	if err != nil {
		return nil, err
	}

	return findAlbTargetGroupTarget(targets, parts[1], parts[2]), nil
}

// findAlbTargetGroupTarget picks this resource's own item from the describe
// list: the second id segment matches either the registered TargetIp or the
// cloud-reported TargetId (an import may use the instance id), and the port
// must match as well.
func findAlbTargetGroupTarget(targets []*albv20251030.TargetOutput, targetKey string, port string) *albv20251030.TargetOutput {
	for _, target := range targets {
		if target == nil || target.Port == nil {
			continue
		}

		if strconv.FormatUint(*target.Port, 10) != port {
			continue
		}

		if (target.TargetIp != nil && *target.TargetIp == targetKey) ||
			(target.TargetId != nil && *target.TargetId == targetKey) {
			return target
		}
	}

	return nil
}

// refreshAlbTargetGroupTargetModel copies the cloud-side values into the model
// during a Read refresh. User-configurable attributes keep the previous value
// when the cloud omits them, so a state imported with nothing but the id still
// converges on the cloud answer.
func refreshAlbTargetGroupTargetModel(m *AlbTargetGroupTargetResourceModel, targetGroupId string, item *albv20251030.TargetOutput) diag.Diagnostics {
	if item == nil {
		return nil
	}

	m.TargetGroupId = fwHelper.StringValueOrPrev(&targetGroupId, m.TargetGroupId)
	m.TargetIp = fwHelper.StringValueOrPrev(item.TargetIp, m.TargetIp)
	m.Port = fwHelper.Int64ValueFromUintOrPrev(item.Port, m.Port)
	m.Weight = fwHelper.Int64ValueFromUintOrPrev(item.Weight, m.Weight)

	return nil
}

// applyAlbTargetGroupTargetCloudValues merges the cloud answer into a model
// that is about to be persisted after an apply. Attributes whose plan value is
// already known keep that value verbatim (the plan-equality invariant of the
// apply read-back); only attributes that were unknown at plan time adopt the
// cloud answer, so no unknown value can leak into the state. Drift is
// reported by Read instead.
func applyAlbTargetGroupTargetCloudValues(m *AlbTargetGroupTargetResourceModel, item *albv20251030.TargetOutput) {
	if item == nil {
		return
	}

	if m.Weight.IsUnknown() {
		m.Weight = fwHelper.Int64ValueFromUint(item.Weight)
	}
}

// normalizeAlbTargetGroupTargetComputedUnknowns rewrites unknown computed
// attributes to null so the model can be persisted into state before the
// read-back fills them with the cloud-side values.
func normalizeAlbTargetGroupTargetComputedUnknowns(m *AlbTargetGroupTargetResourceModel) {
	if m.Weight.IsUnknown() {
		m.Weight = types.Int64Null()
	}
}
