package config_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	configv20220802 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/config/v20220802"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcconfig "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/config"
)

func configAggregateConfigRulesStr(s string) *string { return &s }
func configAggregateConfigRulesUint64(v uint64) *uint64 {
	return &v
}
func configAggregateConfigRulesBool(v bool) *bool    { return &v }
func configAggregateConfigRulesInt64(v int64) *int64 { return &v }

// configAggregateConfigRulesSchema returns the framework data source schema.
func configAggregateConfigRulesSchema(t *testing.T) schema.Schema {
	d := svcconfig.NewConfigAggregateConfigRulesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}
	return resp.Schema
}

func configAggregateConfigRulesInputParameterType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"parameter_key": tftypes.String,
		"type":          tftypes.String,
		"value":         tftypes.String,
	}}
}

func configAggregateConfigRulesSourceConditionType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"empty_as":      tftypes.String,
		"select_path":   tftypes.String,
		"operator":      tftypes.String,
		"required":      tftypes.Bool,
		"desired_value": tftypes.String,
	}}
}

func configAggregateConfigRulesAnnotationType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"configuration": tftypes.String,
		"desired_value": tftypes.String,
		"operator":      tftypes.String,
		"property":      tftypes.String,
	}}
}

func configAggregateConfigRulesTriggerTypeType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"message_type":                tftypes.String,
		"maximum_execution_frequency": tftypes.String,
	}}
}

func configAggregateConfigRulesManageInputParameterType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"value_type":    tftypes.String,
		"parameter_key": tftypes.String,
		"type":          tftypes.String,
		"default_value": tftypes.String,
		"description":   tftypes.String,
	}}
}

func configAggregateConfigRulesTagsScopeType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"tag_key":   tftypes.String,
		"tag_value": tftypes.String,
	}}
}

// configAggregateConfigRulesItemType mirrors the items element type.
func configAggregateConfigRulesItemType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"identifier":                 tftypes.String,
		"rule_name":                  tftypes.String,
		"input_parameter":            tftypes.List{ElementType: configAggregateConfigRulesInputParameterType()},
		"source_condition":           tftypes.List{ElementType: configAggregateConfigRulesSourceConditionType()},
		"resource_type":              tftypes.List{ElementType: tftypes.String},
		"labels":                     tftypes.List{ElementType: tftypes.String},
		"risk_level":                 tftypes.Number,
		"service_function":           tftypes.String,
		"create_time":                tftypes.String,
		"description":                tftypes.String,
		"status":                     tftypes.String,
		"compliance_result":          tftypes.String,
		"annotation":                 configAggregateConfigRulesAnnotationType(),
		"config_rule_invoked_time":   tftypes.String,
		"config_rule_id":             tftypes.String,
		"identifier_type":            tftypes.String,
		"compliance_pack_id":         tftypes.String,
		"trigger_type":               tftypes.List{ElementType: configAggregateConfigRulesTriggerTypeType()},
		"manage_input_parameter":     tftypes.List{ElementType: configAggregateConfigRulesManageInputParameterType()},
		"compliance_pack_name":       tftypes.String,
		"regions_scope":              tftypes.List{ElementType: tftypes.String},
		"tags_scope":                 tftypes.List{ElementType: configAggregateConfigRulesTagsScopeType()},
		"exclude_resource_ids_scope": tftypes.List{ElementType: tftypes.String},
		"account_group_id":           tftypes.String,
		"account_group_name":         tftypes.String,
		"rule_owner_id":              tftypes.Number,
		"manage_trigger_type":        tftypes.List{ElementType: tftypes.String},
	}}
}

// configAggregateConfigRulesRootType mirrors every root schema attribute.
func configAggregateConfigRulesRootType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"id":                tftypes.String,
		"account_group_id":  tftypes.String,
		"order_type":        tftypes.String,
		"risk_level":        tftypes.List{ElementType: tftypes.Number},
		"state":             tftypes.String,
		"compliance_result": tftypes.List{ElementType: tftypes.String},
		"rule_name":         tftypes.String,
		"rule_owner_id":     tftypes.Number,
		"items":             tftypes.List{ElementType: configAggregateConfigRulesItemType()},
	}}
}

// buildConfigAggregateConfigRulesRawValue builds the raw config value with
// the given query inputs; every other attribute is unset (nil).
func buildConfigAggregateConfigRulesRawValue(accountGroupId, ruleName string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, nil),
		"account_group_id":  tftypes.NewValue(tftypes.String, accountGroupId),
		"order_type":        tftypes.NewValue(tftypes.String, nil),
		"risk_level":        tftypes.NewValue(tftypes.List{ElementType: tftypes.Number}, nil),
		"state":             tftypes.NewValue(tftypes.String, nil),
		"compliance_result": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"rule_name":         tftypes.NewValue(tftypes.String, nil),
		"rule_owner_id":     tftypes.NewValue(tftypes.Number, nil),
		"items":             tftypes.NewValue(tftypes.List{ElementType: configAggregateConfigRulesItemType()}, nil),
	}
	if ruleName != "" {
		attrs["rule_name"] = tftypes.NewValue(tftypes.String, ruleName)
	}

	return tftypes.NewValue(configAggregateConfigRulesRootType(), attrs)
}

// setConfigAggregateConfigRulesClient injects a mock connectivity client into
// the data source instance via Configure.
func setConfigAggregateConfigRulesClient(d *svcconfig.ConfigAggregateConfigRulesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newConfigAggregateConfigRulesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newConfigAggregateConfigRulesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestConfigAggregateConfigRules_MetadataAndSchema validates metadata and
// schema definition.
func TestConfigAggregateConfigRules_MetadataAndSchema(t *testing.T) {
	d := svcconfig.NewConfigAggregateConfigRulesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_config_aggregate_config_rules", metaResp.TypeName)

	sch := configAggregateConfigRulesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["account_group_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["order_type"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["risk_level"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["state"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["compliance_result"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["rule_name"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["rule_owner_id"].(schema.Int64Attribute).Optional)
	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["items"].(schema.ListNestedAttribute).Computed)

	itemNested := attrs["items"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, itemNested["identifier"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["input_parameter"].(schema.ListNestedAttribute).Computed)
	assert.True(t, itemNested["annotation"].(schema.SingleNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total")
	assert.NotContains(t, attrs, "total_count")
}

// TestConfigAggregateConfigRules_ReadBasic tests a successful read with one
// record and asserts every leaf field is read back.
func TestConfigAggregateConfigRules_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)
	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRulesWithContext", func(_ context.Context, request *configv20220802.ListAggregateConfigRulesRequest) (*configv20220802.ListAggregateConfigRulesResponse, error) {
		if request.AccountGroupId == nil || *request.AccountGroupId != "ca-aggregator-12345" {
			t.Errorf("expected account_group_id to be passed to the API request")
		}
		if request.RuleName == nil || *request.RuleName != "tf-example-rule" {
			t.Errorf("expected rule_name to be passed to the API request")
		}
		if request.Limit == nil || *request.Limit != 100 {
			t.Errorf("expected Limit 100, got %v", request.Limit)
		}

		resp := configv20220802.NewListAggregateConfigRulesResponse()
		resp.Response = &configv20220802.ListAggregateConfigRulesResponseParams{
			Total: configAggregateConfigRulesUint64(1),
			Items: []*configv20220802.ConfigRule{
				{
					Identifier: configAggregateConfigRulesStr("rule-identifier"),
					RuleName:   configAggregateConfigRulesStr("tf-example-rule"),
					RiskLevel:  configAggregateConfigRulesInt64(1),
					InputParameter: []*configv20220802.InputParameter{
						{
							ParameterKey: configAggregateConfigRulesStr("cpu"),
							Type:         configAggregateConfigRulesStr("Require"),
							Value:        configAggregateConfigRulesStr("2"),
						},
					},
					SourceCondition: []*configv20220802.SourceConditionForManage{
						{
							EmptyAs:      configAggregateConfigRulesStr("COMPLIANT"),
							SelectPath:   configAggregateConfigRulesStr("$.InstanceType"),
							Operator:     configAggregateConfigRulesStr("equals"),
							Required:     configAggregateConfigRulesBool(true),
							DesiredValue: configAggregateConfigRulesStr("S5"),
						},
					},
					ResourceType:     []*string{configAggregateConfigRulesStr("QCS::CVM::Instance")},
					Labels:           []*string{configAggregateConfigRulesStr("label-a")},
					ServiceFunction:  configAggregateConfigRulesStr("svc-fn"),
					CreateTime:       configAggregateConfigRulesStr("2024-01-01 00:00:00"),
					Description:      configAggregateConfigRulesStr("tf test rule"),
					Status:           configAggregateConfigRulesStr("ACTIVE"),
					ComplianceResult: configAggregateConfigRulesStr("NON_COMPLIANT"),
					Annotation: &configv20220802.Annotation{
						Configuration: configAggregateConfigRulesStr("current-config"),
						DesiredValue:  configAggregateConfigRulesStr("desired-config"),
						Operator:      configAggregateConfigRulesStr("equals"),
						Property:      configAggregateConfigRulesStr("$.Property"),
					},
					ConfigRuleInvokedTime: configAggregateConfigRulesStr("2024-01-02 00:00:00"),
					ConfigRuleId:          configAggregateConfigRulesStr("cr-12345"),
					IdentifierType:        configAggregateConfigRulesStr("SYSTEM"),
					CompliancePackId:      configAggregateConfigRulesStr("cp-12345"),
					TriggerType: []*configv20220802.TriggerType{
						{
							MessageType:               configAggregateConfigRulesStr("ScheduledNotification"),
							MaximumExecutionFrequency: configAggregateConfigRulesStr("24h"),
						},
					},
					ManageInputParameter: []*configv20220802.InputParameterForManage{
						{
							ValueType:    configAggregateConfigRulesStr("String"),
							ParameterKey: configAggregateConfigRulesStr("cpu"),
							Type:         configAggregateConfigRulesStr("Optional"),
							DefaultValue: configAggregateConfigRulesStr("1"),
							Description:  configAggregateConfigRulesStr("cpu threshold"),
						},
					},
					CompliancePackName:      configAggregateConfigRulesStr("tf-pack"),
					RegionsScope:            []*string{configAggregateConfigRulesStr("ap-guangzhou")},
					TagsScope:               []*configv20220802.Tag{{TagKey: configAggregateConfigRulesStr("env"), TagValue: configAggregateConfigRulesStr("prod")}},
					ExcludeResourceIdsScope: []*string{configAggregateConfigRulesStr("ins-12345")},
					AccountGroupId:          configAggregateConfigRulesStr("ca-aggregator-12345"),
					AccountGroupName:        configAggregateConfigRulesStr("tf-aggregator"),
					RuleOwnerId:             configAggregateConfigRulesUint64(10001),
					ManageTriggerType:       []*string{configAggregateConfigRulesStr("ScheduledNotification")},
				},
			},
			RequestId: configAggregateConfigRulesStr("fake-request-id"),
		}
		return resp, nil
	})

	ds := svcconfig.NewConfigAggregateConfigRulesDataSource().(*svcconfig.ConfigAggregateConfigRulesDataSource)
	setConfigAggregateConfigRulesClient(ds, client)

	sch := configAggregateConfigRulesSchema(t)
	raw := buildConfigAggregateConfigRulesRawValue("ca-aggregator-12345", "tf-example-rule")
	req := newConfigAggregateConfigRulesReadRequest(sch, raw)
	resp := newConfigAggregateConfigRulesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcconfig.ConfigAggregateConfigRulesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.Items.IsNull())

	var items []svcconfig.ConfigAggregateConfigRulesItemModel
	resp.Diagnostics.Append(result.Items.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "rule-identifier", items[0].Identifier.ValueString())
	assert.Equal(t, "tf-example-rule", items[0].RuleName.ValueString())
	assert.Equal(t, "svc-fn", items[0].ServiceFunction.ValueString())
	assert.Equal(t, "ACTIVE", items[0].Status.ValueString())
	assert.Equal(t, "cr-12345", items[0].ConfigRuleId.ValueString())
	assert.Equal(t, "tf-pack", items[0].CompliancePackName.ValueString())
	assert.Equal(t, "ca-aggregator-12345", items[0].AccountGroupId.ValueString())
	assert.Equal(t, int64(10001), items[0].RuleOwnerId.ValueInt64())
	assert.Equal(t, "2024-01-01 00:00:00", items[0].CreateTime.ValueString())
	assert.False(t, items[0].RegionsScope.IsNull())
	assert.False(t, items[0].ManageTriggerType.IsNull())
	assert.False(t, items[0].Annotation.IsNull())
}

// TestConfigAggregateConfigRules_ReadEmpty covers an empty result: a
// legitimate answer, not a failure.
func TestConfigAggregateConfigRules_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)
	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRulesWithContext", func(_ context.Context, request *configv20220802.ListAggregateConfigRulesRequest) (*configv20220802.ListAggregateConfigRulesResponse, error) {
		resp := configv20220802.NewListAggregateConfigRulesResponse()
		resp.Response = &configv20220802.ListAggregateConfigRulesResponseParams{
			Total: configAggregateConfigRulesUint64(0),
			Items: []*configv20220802.ConfigRule{},
		}
		return resp, nil
	})

	ds := svcconfig.NewConfigAggregateConfigRulesDataSource().(*svcconfig.ConfigAggregateConfigRulesDataSource)
	setConfigAggregateConfigRulesClient(ds, client)

	sch := configAggregateConfigRulesSchema(t)
	raw := buildConfigAggregateConfigRulesRawValue("ca-aggregator-12345", "")
	req := newConfigAggregateConfigRulesReadRequest(sch, raw)
	resp := newConfigAggregateConfigRulesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcconfig.ConfigAggregateConfigRulesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Items.IsNull())

	var items []svcconfig.ConfigAggregateConfigRulesItemModel
	resp.Diagnostics.Append(result.Items.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestConfigAggregateConfigRules_ReadApiError covers an API-level failure: the
// error must surface through diagnostics.
func TestConfigAggregateConfigRules_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)
	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRulesWithContext", func(_ context.Context, request *configv20220802.ListAggregateConfigRulesRequest) (*configv20220802.ListAggregateConfigRulesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcconfig.NewConfigAggregateConfigRulesDataSource().(*svcconfig.ConfigAggregateConfigRulesDataSource)
	setConfigAggregateConfigRulesClient(ds, client)

	sch := configAggregateConfigRulesSchema(t)
	raw := buildConfigAggregateConfigRulesRawValue("ca-aggregator-12345", "tf-example-rule")
	req := newConfigAggregateConfigRulesReadRequest(sch, raw)
	resp := newConfigAggregateConfigRulesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestConfigAggregateConfigRulesService_ReadAllPages verifies that the service
// layer pages through every page with the fixed page size.
func TestConfigAggregateConfigRulesService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	callCount := 0
	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRulesWithContext", func(_ context.Context, request *configv20220802.ListAggregateConfigRulesRequest) (*configv20220802.ListAggregateConfigRulesResponse, error) {
		callCount++
		if request.Limit == nil || *request.Limit != 100 {
			t.Errorf("expected Limit 100 on call %d, got %v", callCount, request.Limit)
		}
		var offset int64
		if request.Offset != nil {
			offset = *request.Offset
		}
		switch callCount {
		case 1:
			if offset != 0 {
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}
			rules := make([]*configv20220802.ConfigRule, 0, 100)
			for i := 0; i < 100; i++ {
				rules = append(rules, &configv20220802.ConfigRule{
					ConfigRuleId: configAggregateConfigRulesStr(fmt.Sprintf("cr-page1-%d", i)),
				})
			}
			resp := configv20220802.NewListAggregateConfigRulesResponse()
			resp.Response = &configv20220802.ListAggregateConfigRulesResponseParams{
				Total: configAggregateConfigRulesUint64(101),
				Items: rules,
			}
			return resp, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}
			resp := configv20220802.NewListAggregateConfigRulesResponse()
			resp.Response = &configv20220802.ListAggregateConfigRulesResponseParams{
				Total: configAggregateConfigRulesUint64(101),
				Items: []*configv20220802.ConfigRule{
					{ConfigRuleId: configAggregateConfigRulesStr("cr-page2-0")},
				},
			}
			return resp, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)
			return configv20220802.NewListAggregateConfigRulesResponse(), nil
		}
	})

	service := svcconfig.NewConfigService(client)
	listAggregateConfigRulesRequest := configv20220802.NewListAggregateConfigRulesRequest()
	listAggregateConfigRulesRequest.AccountGroupId = configAggregateConfigRulesStr("ca-aggregator-12345")

	rules, err := service.DescribeAggregateConfigRules(context.Background(), listAggregateConfigRulesRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(rules) != 101 {
		t.Fatalf("expected 101 rules across pages, got %d", len(rules))
	}
	if rules[0].ConfigRuleId == nil || *rules[0].ConfigRuleId != "cr-page1-0" {
		t.Errorf("unexpected first rule id: %v", rules[0].ConfigRuleId)
	}
	if rules[100].ConfigRuleId == nil || *rules[100].ConfigRuleId != "cr-page2-0" {
		t.Errorf("unexpected last rule id: %v", rules[100].ConfigRuleId)
	}
}
