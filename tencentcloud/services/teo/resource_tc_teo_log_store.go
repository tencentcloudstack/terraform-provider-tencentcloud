package teo

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. Only assert the extension interfaces;
// the base resource.Resource interface is checked implicitly by the factory
// return value.
var (
	_ resource.ResourceWithConfigure   = &TeoLogStoreResource{}
	_ resource.ResourceWithImportState = &TeoLogStoreResource{}
)

// NewTeoLogStoreResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewTeoLogStoreResource() resource.Resource {
	return &TeoLogStoreResource{}
}

// TeoLogStoreResource implements resource.Resource for
// tencentcloud_teo_log_store.
type TeoLogStoreResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// TeoLogStoreResourceModel maps the schema attributes; each attribute appears
// exactly once.
type TeoLogStoreResourceModel struct {
	Id            types.String `tfsdk:"id"`
	ZoneId        types.String `tfsdk:"zone_id"`
	LogType       types.String `tfsdk:"log_type"`
	Area          types.String `tfsdk:"area"`
	RetentionDays types.Int64  `tfsdk:"retention_days"`
}

func (r *TeoLogStoreResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_teo_log_store"
}

func (r *TeoLogStoreResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a TEO log store.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// zone_id / log_type / area are not covered by ModifyLogStore (the
			// ZoneId it carries is addressing context only), so they carry a
			// replace modifier: a change replaces the resource.
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the site to which the log store belongs.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"log_type": schema.StringAttribute{
				Required:    true,
				Description: "Log type. Valid values: l7-access-logs: Layer-7 access logs; web-attack: Managed rule logs.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"area": schema.StringAttribute{
				Required:    true,
				Description: "Data region. Valid values: mainland: Chinese mainland; overseas: Global (excluding the Chinese mainland).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// retention_days is covered by ModifyLogStore, so it carries NO
			// replace modifier: a change updates the log store in place.
			"retention_days": schema.Int64Attribute{
				Required:    true,
				Description: "The retention period of logs in the log repository, in the unit of days. Valid values: 31; 183; 365. Note: After the log retention period is modified, both existing logs and new logs will be evicted according to the modified retention period, which takes effect in about 24 hours. You cannot modify the retention period again before the previous modification takes effect. Modify it with caution.",
			},
		},
	}
}

// Create handles `terraform apply` for new resources.
func (r *TeoLogStoreResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TeoLogStoreResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createLogStoreRequest := teov20220901.NewCreateLogStoreRequest()
	createLogStoreRequest.ZoneId = fwHelper.StringPointerFromValue(plan.ZoneId)
	createLogStoreRequest.LogType = fwHelper.StringPointerFromValue(plan.LogType)
	createLogStoreRequest.Area = fwHelper.StringPointerFromValue(plan.Area)
	createLogStoreRequest.RetentionDays = fwHelper.Int64PointerFromValue(plan.RetentionDays)

	service := NewTeoService(r.Client())

	logStoreId, err := service.CreateLogStore(ctx, createLogStoreRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating TEO log store",
			fmt.Sprintf("CreateLogStore failed: %v", err),
		)

		return
	}

	if logStoreId == "" {
		resp.Diagnostics.AddError(
			"Error creating TEO log store",
			"CreateLogStore returned an empty log store id.",
		)

		return
	}

	plan.Id = types.StringValue(logStoreId)

	// Persist the identity before reading back so a partial failure still
	// leaves a destroyable resource in state. All other attributes are
	// user-configured and known at this point — there is nothing unknown to
	// normalize.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	logStores, err := service.DescribeLogStores(ctx, newTeoLogStoreDescribeRequest(plan.ZoneId.ValueString(), logStoreId))
	if err != nil {
		resp.Diagnostics.AddError("Error reading TEO log store after create", err.Error())
		return
	}

	item := findTeoLogStore(logStores, logStoreId)
	if item == nil {
		resp.Diagnostics.AddError(
			"TEO log store not readable after create",
			fmt.Sprintf("log store %s was created but cannot be read back", plan.Id.ValueString()),
		)

		return
	}

	// Every configurable attribute was user-set and known in the plan, so the
	// state keeps the planned values verbatim; the read-back above confirmed
	// the log store is readable.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *TeoLogStoreResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TeoLogStoreResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	logStoreId := state.Id.ValueString()

	service := NewTeoService(r.Client())

	logStores, err := service.DescribeLogStores(ctx, newTeoLogStoreDescribeRequest(state.ZoneId.ValueString(), logStoreId))
	if err != nil {
		resp.Diagnostics.AddError("Error reading TEO log store", err.Error())
		return
	}

	item := findTeoLogStore(logStores, logStoreId)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("TEO log store %s not found, removing from state.", state.Id.ValueString()),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshTeoLogStoreModel(&state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications.
func (r *TeoLogStoreResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TeoLogStoreResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TeoLogStoreResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	logStoreId := state.Id.ValueString()

	service := NewTeoService(r.Client())

	// ModifyLogStore only covers retention_days (zone_id / log_type / area are
	// not modifiable and carry a replace modifier in the schema), so the write
	// API is called only when retention_days changed.
	if !plan.RetentionDays.Equal(state.RetentionDays) {
		modifyLogStoreRequest := teov20220901.NewModifyLogStoreRequest()
		modifyLogStoreRequest.ZoneId = fwHelper.StringPointerFromValue(plan.ZoneId)
		modifyLogStoreRequest.LogStoreId = fwHelper.String(logStoreId)
		modifyLogStoreRequest.RetentionDays = fwHelper.Int64PointerFromValue(plan.RetentionDays)

		if err := service.ModifyLogStore(ctx, modifyLogStoreRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating TEO log store",
				fmt.Sprintf("ModifyLogStore failed: %v", err),
			)

			return
		}
	}

	// The read-back always runs, so the state reflects the resource.
	logStores, err := service.DescribeLogStores(ctx, newTeoLogStoreDescribeRequest(plan.ZoneId.ValueString(), logStoreId))
	if err != nil {
		resp.Diagnostics.AddError("Error reading TEO log store after update", err.Error())
		return
	}

	item := findTeoLogStore(logStores, logStoreId)
	if item == nil {
		resp.Diagnostics.AddError(
			"TEO log store not readable after update",
			fmt.Sprintf("log store %s was updated but cannot be read back", state.Id.ValueString()),
		)

		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion.
func (r *TeoLogStoreResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TeoLogStoreResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteLogStoreRequest := teov20220901.NewDeleteLogStoreRequest()
	deleteLogStoreRequest.ZoneId = fwHelper.StringPointerFromValue(state.ZoneId)
	deleteLogStoreRequest.LogStoreId = fwHelper.String(state.Id.ValueString())

	service := NewTeoService(r.Client())

	if err := service.DeleteLogStore(ctx, deleteLogStoreRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting TEO log store",
			fmt.Sprintf("DeleteLogStore failed: %v", err),
		)

		return
	}
}

// newTeoLogStoreDescribeRequest builds the DescribeLogStores request that
// locates one log store by id. The ZoneIds filter follows the documented form:
// a known zone scopes the query; an empty zone id (possible right after an
// import, before the first Read filled zone_id) queries all zones with ["*"]
// — the log-store-id filter keeps the answer exact either way.
func newTeoLogStoreDescribeRequest(zoneId string, logStoreId string) *teov20220901.DescribeLogStoresRequest {
	describeLogStoresRequest := teov20220901.NewDescribeLogStoresRequest()
	if zoneId == "" {
		describeLogStoresRequest.ZoneIds = []*string{fwHelper.String("*")}
	} else {
		describeLogStoresRequest.ZoneIds = []*string{fwHelper.String(zoneId)}
	}

	describeLogStoresRequest.Filters = []*teov20220901.AdvancedFilter{
		{
			Name:   fwHelper.String("log-store-id"),
			Values: []*string{fwHelper.String(logStoreId)},
		},
	}

	return describeLogStoresRequest
}

// refreshTeoLogStoreModel copies cloud-owned fields into the model for READ
// (refresh / import): the cloud truth is recorded, drift becomes visible.
// Every attribute is user-configurable, so a cloud-omitted field keeps the
// previous value (fwHelper.*ValueOrPrev).
func refreshTeoLogStoreModel(m *TeoLogStoreResourceModel, item *teov20220901.LogStore) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.ZoneId = fwHelper.StringValueOrPrev(item.ZoneId, m.ZoneId)
	m.LogType = fwHelper.StringValueOrPrev(item.LogType, m.LogType)
	m.Area = fwHelper.StringValueOrPrev(item.Area, m.Area)
	m.RetentionDays = fwHelper.Int64ValueOrPrev(item.RetentionDays, m.RetentionDays)

	return diags
}

// findTeoLogStore picks this resource's own item from a describe list —
// DescribeLogStores is a LIST-QUERY shaped API, so the caller filters by the
// log store id and picks its match; no match is not-found.
func findTeoLogStore(logStores []*teov20220901.LogStore, logStoreId string) *teov20220901.LogStore {
	for _, ls := range logStores {
		if ls.LogStoreId != nil && *ls.LogStoreId == logStoreId {
			return ls
		}
	}

	return nil
}
