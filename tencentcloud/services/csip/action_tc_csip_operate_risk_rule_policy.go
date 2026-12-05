package csip

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var _ action.ActionWithConfigure = &CsipOperateRiskRulePolicy{}

// NewCsipOperateRiskRulePolicy is the factory referenced by
// tencentcloud/framework/registry.go to register this action.
func NewCsipOperateRiskRulePolicy() action.Action {
	return &CsipOperateRiskRulePolicy{}
}

// CsipOperateRiskRulePolicy implements action.Action for
// tencentcloud_csip_operate_risk_rule_policy.
type CsipOperateRiskRulePolicy struct {
	fw.ActionWithConfigure
}

// CsipOperateRiskRulePolicyModel maps the schema attributes: INPUT attributes only
// (an action has no state, hence no id and no output attributes).
type CsipOperateRiskRulePolicyModel struct {
	OperateType types.String `tfsdk:"operate_type"`
	RuleIds     types.Set    `tfsdk:"rule_ids"`
	CheckAll    types.Bool   `tfsdk:"check_all"`
	MemberId    types.Set    `tfsdk:"member_id"`
	UserAppId   types.Int64  `tfsdk:"user_app_id"`
}

func (a *CsipOperateRiskRulePolicy) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "tencentcloud_csip_operate_risk_rule_policy"
}

func (a *CsipOperateRiskRulePolicy) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an action to enable or disable the custom risk rule policy via the " +
			"OperateRiskRulePolicy API. This is a one-time operation; no cloud-side state is persisted after the action completes.",
		Attributes: map[string]schema.Attribute{
			"operate_type": schema.StringAttribute{
				Required:    true,
				Description: "Enable or disable.",
			},
			"rule_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Set of risk rule IDs.",
			},
			"check_all": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to select all.",
			},
			"member_id": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Member IDs of the organization account.",
			},
			"user_app_id": schema.Int64Attribute{
				Optional:    true,
				Description: "User AppID.",
			},
		},
	}
}

// Invoke is called to run the logic of the action.
func (a *CsipOperateRiskRulePolicy) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var data CsipOperateRiskRulePolicyModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.OperateType.IsNull() || data.OperateType.IsUnknown() || data.OperateType.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Missing operate_type",
			"operate_type is required and cannot be empty.",
		)
		return
	}

	ruleIds := fwHelper.PointersFromSet[string](ctx, data.RuleIds, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	memberIds := fwHelper.PointersFromSet[string](ctx, data.MemberId, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	operateRiskRulePolicyRequest := csipv20221121.NewOperateRiskRulePolicyRequest()
	operateRiskRulePolicyRequest.OperateType = fwHelper.StringPointerFromValue(data.OperateType)
	operateRiskRulePolicyRequest.RuleIDs = ruleIds
	operateRiskRulePolicyRequest.CheckAll = fwHelper.BoolPointerFromValue(data.CheckAll)
	operateRiskRulePolicyRequest.MemberId = memberIds
	operateRiskRulePolicyRequest.UserAppID = fwHelper.Uint64PointerFromValue(data.UserAppId)

	service := NewCsipService(a.Client())
	if err := service.OperateRiskRulePolicy(ctx, operateRiskRulePolicyRequest); err != nil {
		resp.Diagnostics.AddError(
			"Operating CSIP risk rule policy",
			err.Error(),
		)
		return
	}
}
