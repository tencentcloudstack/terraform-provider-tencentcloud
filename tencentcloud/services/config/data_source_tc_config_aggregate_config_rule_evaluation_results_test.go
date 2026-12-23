package config_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	configv20220802 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/config/v20220802"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcconfig "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/config"
)

func configAggregateRuleResultsStr(s string) *string    { return &s }
func configAggregateRuleResultsUint64(v uint64) *uint64 { return &v }
func configAggregateRuleResultsInt64(v int64) *int64    { return &v }

func configAggregateRuleResultsSchema(t *testing.T) schema.Schema {
	d := svcconfig.NewConfigAggregateConfigRuleEvaluationResultsDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}
	return resp.Schema
}

func configAggregateRuleResultsRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                 tftypes.String,
			"account_group_id":   tftypes.String,
			"config_rule_id":     tftypes.String,
			"resource_type":      tftypes.List{ElementType: tftypes.String},
			"compliance_type":    tftypes.List{ElementType: tftypes.String},
			"resource_owner_id":  tftypes.Number,
			"resource_owner_ids": tftypes.List{ElementType: tftypes.Number},
			"items":              tftypes.List{ElementType: configAggregateRuleResultsItemType()},
		},
	}
}

func configAggregateRuleResultsAnnotationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"configuration": tftypes.String,
			"desired_value": tftypes.String,
			"operator":      tftypes.String,
			"property":      tftypes.String,
		},
	}
}

func configAggregateRuleResultsItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"resource_id":                 tftypes.String,
			"resource_type":               tftypes.String,
			"resource_region":             tftypes.String,
			"resource_name":               tftypes.String,
			"config_rule_id":              tftypes.String,
			"config_rule_name":            tftypes.String,
			"compliance_pack_id":          tftypes.String,
			"risk_level":                  tftypes.Number,
			"annotation":                  configAggregateRuleResultsAnnotationType(),
			"compliance_type":             tftypes.String,
			"invoking_event_message_type": tftypes.String,
			"config_rule_invoked_time":    tftypes.String,
			"result_recorded_time":        tftypes.String,
			"resource_owner_id":           tftypes.Number,
			"resource_owner_name":         tftypes.String,
		},
	}
}

// buildConfigAggregateRuleResultsRawValue builds the raw config value with the
// given query inputs; every other attribute is unset (nil).
func buildConfigAggregateRuleResultsRawValue(accountGroupId, configRuleId string, resourceTypes, complianceTypes []string, ownerIds []float64) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, nil),
		"account_group_id":  tftypes.NewValue(tftypes.String, accountGroupId),
		"config_rule_id":    tftypes.NewValue(tftypes.String, configRuleId),
		"resource_owner_id": tftypes.NewValue(tftypes.Number, nil),
		"items":             tftypes.NewValue(tftypes.List{ElementType: configAggregateRuleResultsItemType()}, nil),
	}

	strListType := tftypes.List{ElementType: tftypes.String}
	if len(resourceTypes) == 0 {
		attrs["resource_type"] = tftypes.NewValue(strListType, nil)
	} else {
		vals := make([]tftypes.Value, 0, len(resourceTypes))
		for _, v := range resourceTypes {
			vals = append(vals, tftypes.NewValue(tftypes.String, v))
		}
		attrs["resource_type"] = tftypes.NewValue(strListType, vals)
	}

	if len(complianceTypes) == 0 {
		attrs["compliance_type"] = tftypes.NewValue(strListType, nil)
	} else {
		vals := make([]tftypes.Value, 0, len(complianceTypes))
		for _, v := range complianceTypes {
			vals = append(vals, tftypes.NewValue(tftypes.String, v))
		}
		attrs["compliance_type"] = tftypes.NewValue(strListType, vals)
	}

	numListType := tftypes.List{ElementType: tftypes.Number}
	if len(ownerIds) == 0 {
		attrs["resource_owner_ids"] = tftypes.NewValue(numListType, nil)
	} else {
		vals := make([]tftypes.Value, 0, len(ownerIds))
		for _, v := range ownerIds {
			vals = append(vals, tftypes.NewValue(tftypes.Number, v))
		}
		attrs["resource_owner_ids"] = tftypes.NewValue(numListType, vals)
	}

	return tftypes.NewValue(configAggregateRuleResultsRootType(), attrs)
}

func setConfigAggregateRuleResultsClient(d *svcconfig.ConfigAggregateConfigRuleEvaluationResultsDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newConfigAggregateRuleResultsReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch
	return req
}

func newConfigAggregateRuleResultsReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch
	return resp
}

// TestConfigAggregateConfigRuleEvaluationResults_MetadataAndSchema validates
// metadata and schema definition.
func TestConfigAggregateConfigRuleEvaluationResults_MetadataAndSchema(t *testing.T) {
	d := svcconfig.NewConfigAggregateConfigRuleEvaluationResultsDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_config_aggregate_config_rule_evaluation_results", metaResp.TypeName)

	sch := configAggregateRuleResultsSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["account_group_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["config_rule_id"].(schema.StringAttribute).Required)

	for _, opt := range []string{"resource_type", "compliance_type", "resource_owner_ids"} {
		attr, ok := attrs[opt].(schema.ListAttribute)
		assert.True(t, ok, "attribute %s should be ListAttribute", opt)
		assert.True(t, attr.Optional, "attribute %s should be Optional", opt)
	}
	assert.True(t, attrs["resource_owner_id"].(schema.Int64Attribute).Optional)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total")

	assert.True(t, attrs["items"].(schema.ListNestedAttribute).Computed)

	nested := attrs["items"].(schema.ListNestedAttribute).NestedObject.Attributes
	for _, leaf := range []string{"resource_id", "resource_type", "resource_region", "resource_name", "config_rule_id", "config_rule_name", "compliance_pack_id", "compliance_type", "invoking_event_message_type", "config_rule_invoked_time", "result_recorded_time", "resource_owner_name"} {
		nestedAttr, ok := nested[leaf].(schema.StringAttribute)
		assert.True(t, ok, "nested attribute %s should be StringAttribute", leaf)
		assert.True(t, nestedAttr.Computed, "nested attribute %s should be Computed", leaf)
	}
	assert.True(t, nested["risk_level"].(schema.Int64Attribute).Computed)
	assert.True(t, nested["resource_owner_id"].(schema.Int64Attribute).Computed)

	annotationAttr, ok := nested["annotation"].(schema.SingleNestedAttribute)
	assert.True(t, ok, "annotation should be SingleNestedAttribute")
	assert.True(t, annotationAttr.Computed)
	for _, leaf := range []string{"configuration", "desired_value", "operator", "property"} {
		annotationLeaf, ok := annotationAttr.Attributes[leaf].(schema.StringAttribute)
		assert.True(t, ok, "annotation attribute %s should be StringAttribute", leaf)
		assert.True(t, annotationLeaf.Computed, "annotation attribute %s should be Computed", leaf)
	}
}

// TestConfigAggregateConfigRuleEvaluationResults_ReadBasic tests a successful
// read with one record and asserts every leaf field is read back.
func TestConfigAggregateConfigRuleEvaluationResults_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	var gotRequest *configv20220802.ListAggregateConfigRuleEvaluationResultsRequest
	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRuleEvaluationResults", func(request *configv20220802.ListAggregateConfigRuleEvaluationResultsRequest) (*configv20220802.ListAggregateConfigRuleEvaluationResultsResponse, error) {
		gotRequest = request
		resp := configv20220802.NewListAggregateConfigRuleEvaluationResultsResponse()
		resp.Response = &configv20220802.ListAggregateConfigRuleEvaluationResultsResponseParams{
			Total: configAggregateRuleResultsUint64(1),
			Items: []*configv20220802.AggregateEvaluationResult{
				{
					ResourceId:       configAggregateRuleResultsStr("ins-12345"),
					ResourceType:     configAggregateRuleResultsStr("QCS::CVM::Instance"),
					ResourceRegion:   configAggregateRuleResultsStr("ap-guangzhou"),
					ResourceName:     configAggregateRuleResultsStr("tf-test-instance"),
					ConfigRuleId:     configAggregateRuleResultsStr("cr-12345"),
					ConfigRuleName:   configAggregateRuleResultsStr("tf-test-rule"),
					CompliancePackId: configAggregateRuleResultsStr("cp-12345"),
					RiskLevel:        configAggregateRuleResultsInt64(1),
					Annotation: &configv20220802.Annotation{
						Configuration: configAggregateRuleResultsStr("actual-config"),
						DesiredValue:  configAggregateRuleResultsStr("desired-config"),
						Operator:      configAggregateRuleResultsStr("Equal"),
						Property:      configAggregateRuleResultsStr("$.InstanceStatus"),
					},
					ComplianceType:           configAggregateRuleResultsStr("NON_COMPLIANT"),
					InvokingEventMessageType: configAggregateRuleResultsStr("AUTO"),
					ConfigRuleInvokedTime:    configAggregateRuleResultsStr("2024-01-01 00:00:00"),
					ResultRecordedTime:       configAggregateRuleResultsStr("2024-01-01 00:00:01"),
					ResourceOwnerId:          configAggregateRuleResultsUint64(100001),
					ResourceOwnerName:        configAggregateRuleResultsStr("tf-test-owner"),
				},
			},
			RequestId: configAggregateRuleResultsStr("fake-request-id"),
		}
		return resp, nil
	})

	ds := svcconfig.NewConfigAggregateConfigRuleEvaluationResultsDataSource().(*svcconfig.ConfigAggregateConfigRuleEvaluationResultsDataSource)
	setConfigAggregateRuleResultsClient(ds, client)

	sch := configAggregateRuleResultsSchema(t)
	raw := buildConfigAggregateRuleResultsRawValue(
		"ca-aggregator-12345",
		"cr-12345",
		[]string{"QCS::CVM::Instance"},
		[]string{"NON_COMPLIANT"},
		[]float64{100001},
	)
	req := newConfigAggregateRuleResultsReadRequest(sch, raw)
	resp := newConfigAggregateRuleResultsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	assert.NotNil(t, gotRequest)
	assert.Equal(t, "ca-aggregator-12345", *gotRequest.AccountGroupId)
	assert.Equal(t, "cr-12345", *gotRequest.ConfigRuleId)
	assert.Len(t, gotRequest.ResourceType, 1)
	assert.Equal(t, "QCS::CVM::Instance", *gotRequest.ResourceType[0])
	assert.Len(t, gotRequest.ComplianceType, 1)
	assert.Equal(t, "NON_COMPLIANT", *gotRequest.ComplianceType[0])
	assert.Len(t, gotRequest.ResourceOwnerIds, 1)
	assert.Equal(t, uint64(100001), *gotRequest.ResourceOwnerIds[0])

	var result svcconfig.ConfigAggregateConfigRuleEvaluationResultsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.False(t, result.Items.IsNull())

	var items []svcconfig.ConfigAggregateEvaluationResultItemModel
	resp.Diagnostics.Append(result.Items.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "ins-12345", items[0].ResourceId.ValueString())
	assert.Equal(t, "QCS::CVM::Instance", items[0].ResourceType.ValueString())
	assert.Equal(t, "ap-guangzhou", items[0].ResourceRegion.ValueString())
	assert.Equal(t, "tf-test-instance", items[0].ResourceName.ValueString())
	assert.Equal(t, "cr-12345", items[0].ConfigRuleId.ValueString())
	assert.Equal(t, "tf-test-rule", items[0].ConfigRuleName.ValueString())
	assert.Equal(t, "cp-12345", items[0].CompliancePackId.ValueString())
	assert.Equal(t, int64(1), items[0].RiskLevel.ValueInt64())
	assert.Equal(t, "NON_COMPLIANT", items[0].ComplianceType.ValueString())
	assert.Equal(t, "AUTO", items[0].InvokingEventMessageType.ValueString())
	assert.Equal(t, "2024-01-01 00:00:00", items[0].ConfigRuleInvokedTime.ValueString())
	assert.Equal(t, "2024-01-01 00:00:01", items[0].ResultRecordedTime.ValueString())
	assert.Equal(t, int64(100001), items[0].ResourceOwnerId.ValueInt64())
	assert.Equal(t, "tf-test-owner", items[0].ResourceOwnerName.ValueString())

	assert.False(t, items[0].Annotation.IsNull())
	var annotation svcconfig.ConfigAggregateEvaluationResultAnnotationModel
	resp.Diagnostics.Append(items[0].Annotation.As(context.Background(), &annotation, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "actual-config", annotation.Configuration.ValueString())
	assert.Equal(t, "desired-config", annotation.DesiredValue.ValueString())
	assert.Equal(t, "Equal", annotation.Operator.ValueString())
	assert.Equal(t, "$.InstanceStatus", annotation.Property.ValueString())
}

// TestConfigAggregateConfigRuleEvaluationResults_ReadEmpty covers an empty
// result: a legitimate answer, not a failure.
func TestConfigAggregateConfigRuleEvaluationResults_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRuleEvaluationResults", func(request *configv20220802.ListAggregateConfigRuleEvaluationResultsRequest) (*configv20220802.ListAggregateConfigRuleEvaluationResultsResponse, error) {
		resp := configv20220802.NewListAggregateConfigRuleEvaluationResultsResponse()
		resp.Response = &configv20220802.ListAggregateConfigRuleEvaluationResultsResponseParams{
			Total:     configAggregateRuleResultsUint64(0),
			Items:     []*configv20220802.AggregateEvaluationResult{},
			RequestId: configAggregateRuleResultsStr("fake-request-id"),
		}
		return resp, nil
	})

	ds := svcconfig.NewConfigAggregateConfigRuleEvaluationResultsDataSource().(*svcconfig.ConfigAggregateConfigRuleEvaluationResultsDataSource)
	setConfigAggregateRuleResultsClient(ds, client)

	sch := configAggregateRuleResultsSchema(t)
	raw := buildConfigAggregateRuleResultsRawValue("ca-aggregator-empty", "cr-empty", nil, nil, nil)
	req := newConfigAggregateRuleResultsReadRequest(sch, raw)
	resp := newConfigAggregateRuleResultsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "an empty result must not be reported as an error")

	var result svcconfig.ConfigAggregateConfigRuleEvaluationResultsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Items.IsNull())
	assert.Equal(t, 0, len(result.Items.Elements()))
}

// TestConfigAggregateConfigRuleEvaluationResults_ReadRuleNotExist covers a
// missing rule: ResourceNotFound.RuleIsNotExist must be treated as an empty
// result rather than surfaced as an error.
func TestConfigAggregateConfigRuleEvaluationResults_ReadRuleNotExist(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	callCount := 0
	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRuleEvaluationResults", func(request *configv20220802.ListAggregateConfigRuleEvaluationResultsRequest) (*configv20220802.ListAggregateConfigRuleEvaluationResultsResponse, error) {
		callCount++
		return nil, sdkErrors.NewTencentCloudSDKError("ResourceNotFound.RuleIsNotExist", "规则不存在。", "fake-request-id")
	})

	ds := svcconfig.NewConfigAggregateConfigRuleEvaluationResultsDataSource().(*svcconfig.ConfigAggregateConfigRuleEvaluationResultsDataSource)
	setConfigAggregateRuleResultsClient(ds, client)

	sch := configAggregateRuleResultsSchema(t)
	raw := buildConfigAggregateRuleResultsRawValue("ca-aggregator-missing", "cr-missing", nil, nil, nil)
	req := newConfigAggregateRuleResultsReadRequest(sch, raw)
	resp := newConfigAggregateRuleResultsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "ResourceNotFound.RuleIsNotExist must not be reported as an error, got: %v", resp.Diagnostics)
	assert.Equal(t, 1, callCount)

	var result svcconfig.ConfigAggregateConfigRuleEvaluationResultsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.Items.IsNull())
	assert.Equal(t, 0, len(result.Items.Elements()))
}

// TestConfigAggregateConfigRuleEvaluationResults_ReadNullAnnotation covers a
// record whose nullable fields are absent: they must be read back as null.
func TestConfigAggregateConfigRuleEvaluationResults_ReadNullAnnotation(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRuleEvaluationResults", func(request *configv20220802.ListAggregateConfigRuleEvaluationResultsRequest) (*configv20220802.ListAggregateConfigRuleEvaluationResultsResponse, error) {
		resp := configv20220802.NewListAggregateConfigRuleEvaluationResultsResponse()
		resp.Response = &configv20220802.ListAggregateConfigRuleEvaluationResultsResponseParams{
			Total: configAggregateRuleResultsUint64(1),
			Items: []*configv20220802.AggregateEvaluationResult{
				{
					ResourceId:   configAggregateRuleResultsStr("ins-null"),
					ConfigRuleId: configAggregateRuleResultsStr("cr-null"),
				},
			},
			RequestId: configAggregateRuleResultsStr("fake-request-id"),
		}
		return resp, nil
	})

	ds := svcconfig.NewConfigAggregateConfigRuleEvaluationResultsDataSource().(*svcconfig.ConfigAggregateConfigRuleEvaluationResultsDataSource)
	setConfigAggregateRuleResultsClient(ds, client)

	sch := configAggregateRuleResultsSchema(t)
	raw := buildConfigAggregateRuleResultsRawValue("ca-aggregator-null", "cr-null", nil, nil, nil)
	req := newConfigAggregateRuleResultsReadRequest(sch, raw)
	resp := newConfigAggregateRuleResultsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)

	var result svcconfig.ConfigAggregateConfigRuleEvaluationResultsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	var items []svcconfig.ConfigAggregateEvaluationResultItemModel
	resp.Diagnostics.Append(result.Items.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.True(t, items[0].Annotation.IsNull(), "annotation should be null when the API returns nil")
	assert.True(t, items[0].RiskLevel.IsNull(), "risk_level should be null when the API returns nil")
	assert.True(t, items[0].ResourceOwnerId.IsNull(), "resource_owner_id should be null when the API returns nil")
	assert.True(t, items[0].ResourceOwnerName.IsNull(), "resource_owner_name should be null when the API returns nil")
}

// TestConfigAggregateConfigRuleEvaluationResults_ReadApiError covers an
// API-level failure: the error must surface through diagnostics.
func TestConfigAggregateConfigRuleEvaluationResults_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRuleEvaluationResults", func(request *configv20220802.ListAggregateConfigRuleEvaluationResultsRequest) (*configv20220802.ListAggregateConfigRuleEvaluationResultsResponse, error) {
		return nil, fmt.Errorf("[TencentCloudSDKError] Code=InternalError, Message=db error")
	})

	ds := svcconfig.NewConfigAggregateConfigRuleEvaluationResultsDataSource().(*svcconfig.ConfigAggregateConfigRuleEvaluationResultsDataSource)
	setConfigAggregateRuleResultsClient(ds, client)

	sch := configAggregateRuleResultsSchema(t)
	raw := buildConfigAggregateRuleResultsRawValue("ca-aggregator-err", "cr-err", nil, nil, nil)
	req := newConfigAggregateRuleResultsReadRequest(sch, raw)
	resp := newConfigAggregateRuleResultsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError())
	assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Error querying Config aggregate config rule evaluation results")
	assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "InternalError")
}

// TestConfigAggregateConfigRuleEvaluationResultsService_ReadAllPages verifies
// that the service layer loops through every page with the fixed page size and
// returns the complete set (the total count stays internal).
func TestConfigAggregateConfigRuleEvaluationResultsService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	callCount := 0
	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRuleEvaluationResults", func(request *configv20220802.ListAggregateConfigRuleEvaluationResultsRequest) (*configv20220802.ListAggregateConfigRuleEvaluationResultsResponse, error) {
		callCount++
		if request.Limit == nil || *request.Limit != 100 {
			t.Errorf("expected Limit 100 on call %d, got %v", callCount, request.Limit)
		}
		var offset uint64
		if request.Offset != nil {
			offset = *request.Offset
		}
		switch callCount {
		case 1:
			if offset != 0 {
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}
			items := make([]*configv20220802.AggregateEvaluationResult, 0, 100)
			for i := 0; i < 100; i++ {
				items = append(items, &configv20220802.AggregateEvaluationResult{
					ResourceId: configAggregateRuleResultsStr(fmt.Sprintf("ins-page1-%d", i)),
				})
			}
			return &configv20220802.ListAggregateConfigRuleEvaluationResultsResponse{Response: &configv20220802.ListAggregateConfigRuleEvaluationResultsResponseParams{
				Total:     configAggregateRuleResultsUint64(101),
				Items:     items,
				RequestId: configAggregateRuleResultsStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}
			return &configv20220802.ListAggregateConfigRuleEvaluationResultsResponse{Response: &configv20220802.ListAggregateConfigRuleEvaluationResultsResponseParams{
				Total: configAggregateRuleResultsUint64(101),
				Items: []*configv20220802.AggregateEvaluationResult{
					{ResourceId: configAggregateRuleResultsStr("ins-page2-0")},
				},
				RequestId: configAggregateRuleResultsStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)
			return &configv20220802.ListAggregateConfigRuleEvaluationResultsResponse{}, nil
		}
	})

	service := svcconfig.NewConfigService(client)
	listRequest := configv20220802.NewListAggregateConfigRuleEvaluationResultsRequest()
	listRequest.AccountGroupId = configAggregateRuleResultsStr("ca-aggregator-12345")
	listRequest.ConfigRuleId = configAggregateRuleResultsStr("cr-12345")

	results, err := service.DescribeAggregateConfigRuleEvaluationResults(context.Background(), listRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(results) != 101 {
		t.Fatalf("expected 101 results across pages, got %d", len(results))
	}
	if results[0].ResourceId == nil || *results[0].ResourceId != "ins-page1-0" {
		t.Errorf("unexpected first result id: %v", results[0].ResourceId)
	}
	if results[100].ResourceId == nil || *results[100].ResourceId != "ins-page2-0" {
		t.Errorf("unexpected last result id: %v", results[100].ResourceId)
	}
}
