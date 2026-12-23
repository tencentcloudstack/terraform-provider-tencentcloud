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

	configv20220802 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/config/v20220802"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcconfig "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/config"
)

func ptrStrDSAggregateRuleEval(s string) *string { return &s }
func ptrInt64DSAggregateRuleEval(v int64) *int64 { return &v }

// configAggregateRuleEvalSchema returns the framework data source schema used
// to build the raw config/state value.
func configAggregateRuleEvalSchema(t *testing.T) schema.Schema {
	d := svcconfig.NewConfigAggregateConfigRuleResourceEvaluationResultsDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// configAggregateRuleEvalRootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func configAggregateRuleEvalRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":               tftypes.String,
			"account_group_id": tftypes.String,
			"items":            tftypes.List{ElementType: configAggregateRuleEvalItemType()},
		},
	}
}

// configAggregateRuleEvalAnnotationType builds the tftypes.Object type for the
// annotation attribute.
func configAggregateRuleEvalAnnotationType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"configuration": tftypes.String,
			"desired_value": tftypes.String,
			"operator":      tftypes.String,
			"property":      tftypes.String,
		},
	}
}

// configAggregateRuleEvalTagType builds the tftypes.Object type for the
// resource_tags elements.
func configAggregateRuleEvalTagType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":   tftypes.String,
			"tag_value": tftypes.String,
		},
	}
}

// configAggregateRuleEvalItemType builds the tftypes.Object type for an items
// element.
func configAggregateRuleEvalItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"rule_id":          tftypes.String,
			"rule_name":        tftypes.String,
			"rule_identifier":  tftypes.String,
			"rule_description": tftypes.String,
			"rule_owner_id":    tftypes.Number,
			"rule_risk_level":  tftypes.Number,
			"resource_id":      tftypes.String,
			"resource_type":    tftypes.String,
			"resource_name":    tftypes.String,
			"resource_region":  tftypes.String,
			"resource_tags":    tftypes.List{ElementType: configAggregateRuleEvalTagType()},
			"annotation":       configAggregateRuleEvalAnnotationType(),
		},
	}
}

// buildConfigAggregateRuleEvalRawValue builds the raw config value with the
// given query input; every other attribute is unset (nil).
func buildConfigAggregateRuleEvalRawValue(accountGroupId string) tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, nil),
		"account_group_id": tftypes.NewValue(tftypes.String, accountGroupId),
		"items":            tftypes.NewValue(tftypes.List{ElementType: configAggregateRuleEvalItemType()}, nil),
	}

	return tftypes.NewValue(configAggregateRuleEvalRootType(), attrs)
}

// setConfigAggregateRuleEvalClient injects a mock connectivity client into the
// data source instance via the Configure method.
func setConfigAggregateRuleEvalClient(d *svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

// newConfigAggregateRuleEvalReadRequest builds a ReadRequest with the given
// config value and schema.
func newConfigAggregateRuleEvalReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

// newConfigAggregateRuleEvalReadResponse builds a ReadResponse whose State
// carries the schema, so resp.State.Set can reflect the model into a raw value.
func newConfigAggregateRuleEvalReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// go test ./tencentcloud/services/config/ -run "TestConfigAggregateRuleEval" -v -count=1 -gcflags="all=-l"

// TestConfigAggregateRuleEval_MetadataAndSchema validates metadata and schema
// definition.
func TestConfigAggregateRuleEval_MetadataAndSchema(t *testing.T) {
	d := svcconfig.NewConfigAggregateConfigRuleResourceEvaluationResultsDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_config_aggregate_config_rule_resource_evaluation_results", metaResp.TypeName)

	sch := configAggregateRuleEvalSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["account_group_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["items"].(schema.ListNestedAttribute).Computed)

	nested := attrs["items"].(schema.ListNestedAttribute).NestedObject.Attributes
	for _, leaf := range []string{"rule_id", "rule_name", "rule_identifier", "rule_description", "resource_id", "resource_type", "resource_name", "resource_region"} {
		nestedAttr, ok := nested[leaf].(schema.StringAttribute)
		assert.True(t, ok, "nested attribute %s should be StringAttribute", leaf)
		assert.True(t, nestedAttr.Computed, "nested attribute %s should be Computed", leaf)
	}
	assert.True(t, nested["rule_owner_id"].(schema.Int64Attribute).Computed)
	assert.True(t, nested["rule_risk_level"].(schema.Int64Attribute).Computed)
	assert.True(t, nested["resource_tags"].(schema.ListNestedAttribute).Computed)
	assert.True(t, nested["annotation"].(schema.SingleNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are never exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestConfigAggregateRuleEval_ReadBasic tests a successful read with one
// result and asserts every leaf field is read back.
func TestConfigAggregateRuleEval_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRuleResourceEvaluationResults", func(request *configv20220802.ListAggregateConfigRuleResourceEvaluationResultsRequest) (*configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse, error) {
		if request.AccountGroupId == nil || *request.AccountGroupId != "ca-aggregator-abcdefg" {
			t.Errorf("expected account group id to be passed to the API request")
		}

		return &configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse{
			Response: &configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponseParams{
				Items: []*configv20220802.ConfigRuleResourceEvaluationResult{
					{
						RuleId:          ptrStrDSAggregateRuleEval("cr-12345"),
						RuleName:        ptrStrDSAggregateRuleEval("tf-test-rule"),
						RuleIdentifier:  ptrStrDSAggregateRuleEval("QCS::Config::Rule::Test"),
						RuleDescription: ptrStrDSAggregateRuleEval("tf test rule description"),
						RuleOwnerId:     ptrInt64DSAggregateRuleEval(100000000001),
						RuleRiskLevel:   ptrInt64DSAggregateRuleEval(1),
						ResourceId:      ptrStrDSAggregateRuleEval("ins-abcdefg"),
						ResourceType:    ptrStrDSAggregateRuleEval("QCS::CVM::Instance"),
						ResourceName:    ptrStrDSAggregateRuleEval("tf-test-instance"),
						ResourceRegion:  ptrStrDSAggregateRuleEval("ap-guangzhou"),
						ResourceTags: []*configv20220802.Tag{
							{
								TagKey:   ptrStrDSAggregateRuleEval("env"),
								TagValue: ptrStrDSAggregateRuleEval("test"),
							},
						},
						Annotation: &configv20220802.Annotation{
							Configuration: ptrStrDSAggregateRuleEval("{\"InstanceChargeType\":\"POSTPAID_BY_HOUR\"}"),
							DesiredValue:  ptrStrDSAggregateRuleEval("{\"InstanceChargeType\":\"PREPAID\"}"),
							Operator:      ptrStrDSAggregateRuleEval("equal"),
							Property:      ptrStrDSAggregateRuleEval("$.InstanceChargeType"),
						},
					},
				},
				TotalCount: fwUint64PtrForAggregateRuleEval(1),
				RequestId:  ptrStrDSAggregateRuleEval("fake-request-id"),
			},
		}, nil
	})

	ds := svcconfig.NewConfigAggregateConfigRuleResourceEvaluationResultsDataSource().(*svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsDataSource)
	setConfigAggregateRuleEvalClient(ds, client)

	sch := configAggregateRuleEvalSchema(t)
	raw := buildConfigAggregateRuleEvalRawValue("ca-aggregator-abcdefg")
	req := newConfigAggregateRuleEvalReadRequest(sch, raw)
	resp := newConfigAggregateRuleEvalReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.Items.IsNull())

	var items []svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsItemModel
	resp.Diagnostics.Append(result.Items.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	// Assert every leaf field.
	assert.Equal(t, "cr-12345", items[0].RuleId.ValueString())
	assert.Equal(t, "tf-test-rule", items[0].RuleName.ValueString())
	assert.Equal(t, "QCS::Config::Rule::Test", items[0].RuleIdentifier.ValueString())
	assert.Equal(t, "tf test rule description", items[0].RuleDescription.ValueString())
	assert.Equal(t, int64(100000000001), items[0].RuleOwnerId.ValueInt64())
	assert.Equal(t, int64(1), items[0].RuleRiskLevel.ValueInt64())
	assert.Equal(t, "ins-abcdefg", items[0].ResourceId.ValueString())
	assert.Equal(t, "QCS::CVM::Instance", items[0].ResourceType.ValueString())
	assert.Equal(t, "tf-test-instance", items[0].ResourceName.ValueString())
	assert.Equal(t, "ap-guangzhou", items[0].ResourceRegion.ValueString())

	var tags []svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsResourceTagModel
	resp.Diagnostics.Append(items[0].ResourceTags.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "env", tags[0].TagKey.ValueString())
	assert.Equal(t, "test", tags[0].TagValue.ValueString())

	var annotation svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsAnnotationModel
	resp.Diagnostics.Append(items[0].Annotation.As(context.Background(), &annotation, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "{\"InstanceChargeType\":\"POSTPAID_BY_HOUR\"}", annotation.Configuration.ValueString())
	assert.Equal(t, "{\"InstanceChargeType\":\"PREPAID\"}", annotation.DesiredValue.ValueString())
	assert.Equal(t, "equal", annotation.Operator.ValueString())
	assert.Equal(t, "$.InstanceChargeType", annotation.Property.ValueString())
}

// TestConfigAggregateRuleEval_ReadEmpty covers an empty result: a legitimate
// answer, not a failure — the data source must succeed with an empty list.
func TestConfigAggregateRuleEval_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRuleResourceEvaluationResults", func(request *configv20220802.ListAggregateConfigRuleResourceEvaluationResultsRequest) (*configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse, error) {
		return &configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse{
			Response: &configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponseParams{
				TotalCount: fwUint64PtrForAggregateRuleEval(0),
				RequestId:  ptrStrDSAggregateRuleEval("fake-request-id"),
			},
		}, nil
	})

	ds := svcconfig.NewConfigAggregateConfigRuleResourceEvaluationResultsDataSource().(*svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsDataSource)
	setConfigAggregateRuleEvalClient(ds, client)

	sch := configAggregateRuleEvalSchema(t)
	raw := buildConfigAggregateRuleEvalRawValue("ca-aggregator-empty")
	req := newConfigAggregateRuleEvalReadRequest(sch, raw)
	resp := newConfigAggregateRuleEvalReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "an empty result must not be reported as an error")

	var result svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Items.IsNull())
	assert.Equal(t, 0, len(result.Items.Elements()))
}

// TestConfigAggregateRuleEval_ReadNullFields covers a result whose nullable
// fields are returned as nil by the API. They must be read back as null.
func TestConfigAggregateRuleEval_ReadNullFields(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRuleResourceEvaluationResults", func(request *configv20220802.ListAggregateConfigRuleResourceEvaluationResultsRequest) (*configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse, error) {
		return &configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse{
			Response: &configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponseParams{
				Items: []*configv20220802.ConfigRuleResourceEvaluationResult{
					{
						RuleId: ptrStrDSAggregateRuleEval("cr-nullfields"),
					},
				},
				TotalCount: fwUint64PtrForAggregateRuleEval(1),
				RequestId:  ptrStrDSAggregateRuleEval("fake-request-id"),
			},
		}, nil
	})

	ds := svcconfig.NewConfigAggregateConfigRuleResourceEvaluationResultsDataSource().(*svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsDataSource)
	setConfigAggregateRuleEvalClient(ds, client)

	sch := configAggregateRuleEvalSchema(t)
	raw := buildConfigAggregateRuleEvalRawValue("ca-aggregator-nullfields")
	req := newConfigAggregateRuleEvalReadRequest(sch, raw)
	resp := newConfigAggregateRuleEvalReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError())

	var result svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	var items []svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsItemModel
	resp.Diagnostics.Append(result.Items.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "cr-nullfields", items[0].RuleId.ValueString())
	assert.True(t, items[0].RuleOwnerId.IsNull(), "rule_owner_id should be null when API returns nil")
	assert.True(t, items[0].RuleRiskLevel.IsNull(), "rule_risk_level should be null when API returns nil")
	assert.True(t, items[0].ResourceTags.IsNull(), "resource_tags should be null when API returns nil")
	assert.True(t, items[0].Annotation.IsNull(), "annotation should be null when API returns nil")
}

// TestConfigAggregateRuleEval_ReadApiError covers an API-level failure: the
// error must surface through diagnostics.
func TestConfigAggregateRuleEval_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRuleResourceEvaluationResults", func(request *configv20220802.ListAggregateConfigRuleResourceEvaluationResultsRequest) (*configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcconfig.NewConfigAggregateConfigRuleResourceEvaluationResultsDataSource().(*svcconfig.ConfigAggregateConfigRuleResourceEvaluationResultsDataSource)
	setConfigAggregateRuleEvalClient(ds, client)

	sch := configAggregateRuleEvalSchema(t)
	raw := buildConfigAggregateRuleEvalRawValue("ca-aggregator-error")
	req := newConfigAggregateRuleEvalReadRequest(sch, raw)
	resp := newConfigAggregateRuleEvalReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestConfigAggregateRuleEvalService_ReadAllPages verifies that the service
// layer loops through every page with the fixed page size and returns the
// complete set (the total count stays internal).
func TestConfigAggregateRuleEvalService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	configClient := &configv20220802.Client{}
	patches.ApplyMethodReturn(client, "UseConfigV20220802Client", configClient)

	callCount := 0
	patches.ApplyMethodFunc(configClient, "ListAggregateConfigRuleResourceEvaluationResults", func(request *configv20220802.ListAggregateConfigRuleResourceEvaluationResultsRequest) (*configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse, error) {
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
			items := make([]*configv20220802.ConfigRuleResourceEvaluationResult, 0, 100)
			for i := 0; i < 100; i++ {
				items = append(items, &configv20220802.ConfigRuleResourceEvaluationResult{
					RuleId: ptrStrDSAggregateRuleEval(fmt.Sprintf("cr-page1-%d", i)),
				})
			}

			return &configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse{
				Response: &configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponseParams{
					TotalCount: fwUint64PtrForAggregateRuleEval(101),
					Items:      items,
					RequestId:  ptrStrDSAggregateRuleEval("fake-request-id"),
				},
			}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse{
				Response: &configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponseParams{
					TotalCount: fwUint64PtrForAggregateRuleEval(101),
					Items: []*configv20220802.ConfigRuleResourceEvaluationResult{
						{RuleId: ptrStrDSAggregateRuleEval("cr-page2-0")},
					},
					RequestId: ptrStrDSAggregateRuleEval("fake-request-id"),
				},
			}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse{}, nil
		}
	})

	service := svcconfig.NewConfigService(client)
	listAggregateConfigRuleResourceEvaluationResultsRequest := configv20220802.NewListAggregateConfigRuleResourceEvaluationResultsRequest()
	listAggregateConfigRuleResourceEvaluationResultsRequest.AccountGroupId = ptrStrDSAggregateRuleEval("ca-aggregator-abcdefg")

	results, err := service.DescribeAggregateConfigRuleResourceEvaluationResults(context.Background(), listAggregateConfigRuleResourceEvaluationResultsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(results) != 101 {
		t.Fatalf("expected 101 results across pages, got %d", len(results))
	}
	if results[0].RuleId == nil || *results[0].RuleId != "cr-page1-0" {
		t.Errorf("unexpected first rule id: %v", results[0].RuleId)
	}
	if results[100].RuleId == nil || *results[100].RuleId != "cr-page2-0" {
		t.Errorf("unexpected last rule id: %v", results[100].RuleId)
	}
}

func fwUint64PtrForAggregateRuleEval(v uint64) *uint64 { return &v }
