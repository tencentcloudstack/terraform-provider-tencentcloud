package cngw_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcngw "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cngw"
)

const (
	cngwGatewayTestId             = "gateway-12345"
	cngwGatewayTestName           = "tf-example-gateway"
	cngwGatewayTestRenamedName    = "tf-example-gateway-renamed"
	cngwGatewayTestCloudName      = "tf-example-gateway-normalized"
	cngwGatewayTestDescription    = "created by terraform"
	cngwGatewayTestCloudDesc      = "normalized by cloud"
	cngwGatewayTestType           = "kong"
	cngwGatewayTestVersion        = "2.5.1"
	cngwGatewayTestVpcId          = "vpc-12345678"
	cngwGatewayTestSubnetId       = "subnet-12345678"
	cngwGatewayTestSpec           = "2c4g"
	cngwGatewayTestPromId         = "prom-12345678"
	cngwGatewayTestTagKey         = "env"
	cngwGatewayTestTagValue       = "test"
	cngwGatewayTestZone           = "ap-guangzhou-1"
	cngwGatewayTestSlaveZone      = "ap-guangzhou-2"
	cngwGatewayTestRegion         = "ap-guangzhou"
	cngwGatewayTestInternetPayMod = "BANDWIDTH"
)

// cngwGatewayTestStr returns a pointer to the given string.
func cngwGatewayTestStr(v string) *string { return &v }

// cngwGatewayTestBool returns a pointer to the given bool.
func cngwGatewayTestBool(v bool) *bool { return &v }

// cngwGatewayTestInt64 returns a pointer to the given int64.
func cngwGatewayTestInt64(v int64) *int64 { return &v }

// cngwGatewayTestUint64 returns a pointer to the given uint64.
func cngwGatewayTestUint64(v uint64) *uint64 { return &v }

// cngwGatewayTestTagAttrType mirrors the tags element type.
func cngwGatewayTestTagAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}}
}

// cngwGatewayTestItem builds the Describe response item.
func cngwGatewayTestItem() *cngwv20230418.DescribeCloudNativeAPIGatewayResult {
	return &cngwv20230418.DescribeCloudNativeAPIGatewayResult{
		GatewayId:               cngwGatewayTestStr(cngwGatewayTestId),
		Status:                  cngwGatewayTestStr("Running"),
		Name:                    cngwGatewayTestStr(cngwGatewayTestName),
		Type:                    cngwGatewayTestStr(cngwGatewayTestType),
		GatewayVersion:          cngwGatewayTestStr(cngwGatewayTestVersion),
		NodeConfig:              &cngwv20230418.CloudNativeAPIGatewayNodeConfig{Specification: cngwGatewayTestStr(cngwGatewayTestSpec), Number: cngwGatewayTestInt64(2)},
		VpcConfig:               &cngwv20230418.CloudNativeAPIGatewayVpcConfig{VpcId: cngwGatewayTestStr(cngwGatewayTestVpcId), SubnetId: cngwGatewayTestStr(cngwGatewayTestSubnetId)},
		Description:             cngwGatewayTestStr(cngwGatewayTestDescription),
		Tags:                    []*cngwv20230418.InstanceTagInfo{{TagKey: cngwGatewayTestStr(cngwGatewayTestTagKey), TagValue: cngwGatewayTestStr(cngwGatewayTestTagValue)}},
		EnableCls:               cngwGatewayTestBool(true),
		FeatureVersion:          cngwGatewayTestStr("STANDARD"),
		InternetMaxBandwidthOut: cngwGatewayTestUint64(10),
		EngineRegion:            cngwGatewayTestStr(cngwGatewayTestRegion),
		IngressClassName:        cngwGatewayTestStr(cngwGatewayTestType),
		TradeType:               cngwGatewayTestInt64(0),
		DeleteProtect:           cngwGatewayTestBool(false),
		InternetPayMode:         cngwGatewayTestStr(cngwGatewayTestInternetPayMod),
	}
}

// cngwGatewayTestTimeoutsAttrTypes mirrors the timeouts block attributes.
func cngwGatewayTestTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
	}
}

// cngwGatewayTestModel builds the terraform model used for plan/state. Every
// attribute is explicitly populated with a typed value.
func cngwGatewayTestModel() svcngw.CngwCloudNativeAPIGatewayResourceModel {
	return svcngw.CngwCloudNativeAPIGatewayResourceModel{
		Id:             types.StringValue(cngwGatewayTestId),
		Timeouts:       resourcetimeouts.Value{Object: types.ObjectValueMust(cngwGatewayTestTimeoutsAttrTypes(), map[string]attr.Value{"create": types.StringValue("5s")})},
		Name:           types.StringValue(cngwGatewayTestName),
		Type:           types.StringValue(cngwGatewayTestType),
		GatewayVersion: types.StringValue(cngwGatewayTestVersion),
		NodeConfig: types.ObjectValueMust(map[string]attr.Type{
			"specification": types.StringType,
			"number":        types.Int64Type,
		}, map[string]attr.Value{
			"specification": types.StringValue(cngwGatewayTestSpec),
			"number":        types.Int64Value(2),
		}),
		VpcConfig: types.ObjectValueMust(map[string]attr.Type{
			"vpc_id":    types.StringType,
			"subnet_id": types.StringType,
		}, map[string]attr.Value{
			"vpc_id":    types.StringValue(cngwGatewayTestVpcId),
			"subnet_id": types.StringValue(cngwGatewayTestSubnetId),
		}),
		Description: types.StringValue(cngwGatewayTestDescription),
		Tags: types.SetValueMust(cngwGatewayTestTagAttrType(), []attr.Value{
			types.ObjectValueMust(cngwGatewayTestTagAttrType().AttrTypes, map[string]attr.Value{
				"tag_key":   types.StringValue(cngwGatewayTestTagKey),
				"tag_value": types.StringValue(cngwGatewayTestTagValue),
			}),
		}),
		EnableCls:               types.BoolValue(true),
		FeatureVersion:          types.StringValue("STANDARD"),
		InternetMaxBandwidthOut: types.Int64Value(10),
		EngineRegion:            types.StringValue(cngwGatewayTestRegion),
		IngressClassName:        types.StringValue(cngwGatewayTestType),
		TradeType:               types.Int64Value(0),
		InternetConfig: types.ObjectValueMust(map[string]attr.Type{
			"internet_address_version":   types.StringType,
			"internet_pay_mode":          types.StringType,
			"internet_max_bandwidth_out": types.Int64Type,
			"description":                types.StringType,
			"sla_type":                   types.StringType,
			"multi_zone_flag":            types.BoolType,
			"master_zone_id":             types.StringType,
			"slave_zone_id":              types.StringType,
		}, map[string]attr.Value{
			"internet_address_version":   types.StringValue("IPV4"),
			"internet_pay_mode":          types.StringValue("BANDWIDTH"),
			"internet_max_bandwidth_out": types.Int64Value(10),
			"description":                types.StringValue("tf-example-lb"),
			"sla_type":                   types.StringValue("clb.c2.medium"),
			"multi_zone_flag":            types.BoolValue(true),
			"master_zone_id":             types.StringValue(cngwGatewayTestZone),
			"slave_zone_id":              types.StringValue(cngwGatewayTestSlaveZone),
		}),
		PromId:          types.StringValue(cngwGatewayTestPromId),
		EnableHttpPort:  types.BoolValue(true),
		DeleteProtect:   types.BoolValue(false),
		InternetPayMode: types.StringValue(cngwGatewayTestInternetPayMod),
	}
}

// cngwGatewayTestUnknownModel marks the config-omitted Optional+Computed
// attributes unknown, the way the framework plans them on create.
func cngwGatewayTestUnknownModel() svcngw.CngwCloudNativeAPIGatewayResourceModel {
	m := cngwGatewayTestModel()
	m.Description = types.StringUnknown()
	m.Tags = types.SetUnknown(cngwGatewayTestTagAttrType())
	m.EnableCls = types.BoolUnknown()
	m.DeleteProtect = types.BoolUnknown()
	m.InternetPayMode = types.StringUnknown()

	return m
}

// patchCngwGatewaySdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchCngwGatewaySdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// cngwGatewayTestContext wires the resource to a configured client.
type cngwGatewayTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwGatewayTestContext(t *testing.T) *cngwGatewayTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwCloudNativeAPIGatewayResource()
	configured, ok := res.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithConfigure")
	}

	var configureResp resource.ConfigureResponse
	configured.Configure(
		context.Background(),
		resource.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: connectivityClient}},
		&configureResp,
	)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("failed to configure resource: %v", configureResp.Diagnostics.Errors())
	}

	var schemaResp resource.SchemaResponse
	res.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("failed to build schema: %v", schemaResp.Diagnostics.Errors())
	}

	return &cngwGatewayTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwGatewayTestContext) plan(t *testing.T, m svcngw.CngwCloudNativeAPIGatewayResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwGatewayTestContext) state(t *testing.T, m svcngw.CngwCloudNativeAPIGatewayResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwCloudNativeAPIGatewayMetadata verifies the registered type name.
func TestCngwCloudNativeAPIGatewayMetadata(t *testing.T) {
	ctx := newCngwGatewayTestContext(t)

	var resp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{}, &resp)
	if resp.TypeName != "tencentcloud_cngw_cloud_native_api_gateway" {
		t.Errorf("type name = %q, want tencentcloud_cngw_cloud_native_api_gateway", resp.TypeName)
	}
}

// TestCngwCloudNativeAPIGatewayCreateSuccess verifies that Create sends all
// request fields, tracks the returned gateway id and keeps the known planned
// values verbatim after the read-back.
func TestCngwCloudNativeAPIGatewayCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwGatewayTestContext(t)
	cngwClient := patchCngwGatewaySdkClient(patches, ctx.client)

	var captured *cngwv20230418.CreateCloudNativeAPIGatewayRequest
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGateway", func(req *cngwv20230418.CreateCloudNativeAPIGatewayRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayResponse, error) {
		captured = req

		return &cngwv20230418.CreateCloudNativeAPIGatewayResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayResponseParams{
			Result: &cngwv20230418.CreateCloudNativeAPIGatewayResult{
				GatewayId: cngwGatewayTestStr(cngwGatewayTestId),
				Status:    cngwGatewayTestStr("running"),
			},
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})
	var capturedModify *cngwv20230418.ModifyCloudNativeAPIGatewayRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGateway", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayResponse, error) {
		capturedModify = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayResponseParams{
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGateway", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayResponse, error) {
		normalized := cngwGatewayTestItem()
		normalized.Name = cngwGatewayTestStr(cngwGatewayTestCloudName)

		return &cngwv20230418.DescribeCloudNativeAPIGatewayResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayResponseParams{
			Result:    normalized,
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwGatewayTestModel()
	model.Id = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateCloudNativeAPIGateway request is nil")
	}

	if captured.Name == nil || *captured.Name != cngwGatewayTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, cngwGatewayTestName)
	}

	if captured.Type == nil || *captured.Type != cngwGatewayTestType {
		t.Errorf("create request type = %v, want %q", captured.Type, cngwGatewayTestType)
	}

	if captured.GatewayVersion == nil || *captured.GatewayVersion != cngwGatewayTestVersion {
		t.Errorf("create request gateway_version = %v, want %q", captured.GatewayVersion, cngwGatewayTestVersion)
	}

	if captured.NodeConfig == nil || captured.NodeConfig.Specification == nil || *captured.NodeConfig.Specification != cngwGatewayTestSpec || captured.NodeConfig.Number == nil || *captured.NodeConfig.Number != 2 {
		t.Errorf("create request node_config = %v, want specification %q and number 2", captured.NodeConfig, cngwGatewayTestSpec)
	}

	if captured.VpcConfig == nil || captured.VpcConfig.VpcId == nil || *captured.VpcConfig.VpcId != cngwGatewayTestVpcId || captured.VpcConfig.SubnetId == nil || *captured.VpcConfig.SubnetId != cngwGatewayTestSubnetId {
		t.Errorf("create request vpc_config = %v, want vpc %q and subnet %q", captured.VpcConfig, cngwGatewayTestVpcId, cngwGatewayTestSubnetId)
	}

	if captured.Description == nil || *captured.Description != cngwGatewayTestDescription {
		t.Errorf("create request description = %v, want %q", captured.Description, cngwGatewayTestDescription)
	}

	if len(captured.Tags) != 1 || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != cngwGatewayTestTagKey || captured.Tags[0].TagValue == nil || *captured.Tags[0].TagValue != cngwGatewayTestTagValue {
		t.Errorf("create request tags = %v, want key %q and value %q", captured.Tags, cngwGatewayTestTagKey, cngwGatewayTestTagValue)
	}

	if captured.EnableCls == nil || !*captured.EnableCls {
		t.Errorf("create request enable_cls = %v, want true", captured.EnableCls)
	}

	if captured.FeatureVersion == nil || *captured.FeatureVersion != "STANDARD" {
		t.Errorf("create request feature_version = %v, want STANDARD", captured.FeatureVersion)
	}

	if captured.InternetMaxBandwidthOut == nil || *captured.InternetMaxBandwidthOut != 10 {
		t.Errorf("create request internet_max_bandwidth_out = %v, want 10", captured.InternetMaxBandwidthOut)
	}

	if captured.EngineRegion == nil || *captured.EngineRegion != cngwGatewayTestRegion {
		t.Errorf("create request engine_region = %v, want %q", captured.EngineRegion, cngwGatewayTestRegion)
	}

	if captured.IngressClassName == nil || *captured.IngressClassName != cngwGatewayTestType {
		t.Errorf("create request ingress_class_name = %v, want %q", captured.IngressClassName, cngwGatewayTestType)
	}

	if captured.TradeType == nil || *captured.TradeType != 0 {
		t.Errorf("create request trade_type = %v, want 0", captured.TradeType)
	}

	if captured.InternetConfig == nil || captured.InternetConfig.SlaType == nil || *captured.InternetConfig.SlaType != "clb.c2.medium" || captured.InternetConfig.MultiZoneFlag == nil || !*captured.InternetConfig.MultiZoneFlag {
		t.Errorf("create request internet_config = %v, want sla_type clb.c2.medium and multi_zone_flag true", captured.InternetConfig)
	}

	if captured.PromId == nil || *captured.PromId != cngwGatewayTestPromId {
		t.Errorf("create request prom_id = %v, want %q", captured.PromId, cngwGatewayTestPromId)
	}

	if captured.EnableHttpPort == nil || !*captured.EnableHttpPort {
		t.Errorf("create request enable_http_port = %v, want true", captured.EnableHttpPort)
	}

	if capturedModify == nil {
		t.Fatal("ModifyCloudNativeAPIGateway request is nil: create must apply the update-only fields")
	}

	if capturedModify.GatewayId == nil || *capturedModify.GatewayId != cngwGatewayTestId {
		t.Errorf("first modify request gateway_id = %v, want %q", capturedModify.GatewayId, cngwGatewayTestId)
	}

	if capturedModify.DeleteProtect == nil || *capturedModify.DeleteProtect {
		t.Errorf("first modify request delete_protect = %v, want false", capturedModify.DeleteProtect)
	}

	if capturedModify.InternetPayMode == nil || *capturedModify.InternetPayMode != cngwGatewayTestInternetPayMod {
		t.Errorf("first modify request internet_pay_mode = %v, want %q", capturedModify.InternetPayMode, cngwGatewayTestInternetPayMod)
	}

	var got svcngw.CngwCloudNativeAPIGatewayResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Id.ValueString() != cngwGatewayTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cngwGatewayTestId)
	}

	if got.Name.ValueString() != cngwGatewayTestName {
		t.Errorf("name = %q, want the known planned value %q", got.Name.ValueString(), cngwGatewayTestName)
	}

	if got.Description.ValueString() != cngwGatewayTestDescription {
		t.Errorf("description = %q, want the known planned value %q", got.Description.ValueString(), cngwGatewayTestDescription)
	}

	if got.Tags.IsUnknown() || got.Tags.IsNull() {
		t.Error("tags must be a known set after create")
	}

	if got.InternetConfig.IsUnknown() || got.InternetConfig.IsNull() {
		t.Error("internet_config must be a known object after create")
	}
}

// TestCngwCloudNativeAPIGatewayCreateResolvesUnknowns verifies that Create
// resolves every unknown Optional+Computed attribute from the read-back.
func TestCngwCloudNativeAPIGatewayCreateResolvesUnknowns(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwGatewayTestContext(t)
	cngwClient := patchCngwGatewaySdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGateway", func(req *cngwv20230418.CreateCloudNativeAPIGatewayRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewayResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayResponseParams{
			Result: &cngwv20230418.CreateCloudNativeAPIGatewayResult{
				GatewayId: cngwGatewayTestStr(cngwGatewayTestId),
			},
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGateway", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayResponseParams{
			Result:    cngwGatewayTestItem(),
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwGatewayTestUnknownModel()
	model.Id = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwGatewayTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svcngw.CngwCloudNativeAPIGatewayResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Description.IsUnknown() || got.Description.ValueString() != cngwGatewayTestDescription {
		t.Errorf("description = %v, want the read-back value %q", got.Description, cngwGatewayTestDescription)
	}

	if got.Tags.IsUnknown() || len(got.Tags.Elements()) != 1 {
		t.Errorf("tags = %v, want the read-back tag set", got.Tags)
	}

	if got.EnableCls.IsUnknown() || !got.EnableCls.ValueBool() {
		t.Errorf("enable_cls = %v, want true", got.EnableCls)
	}

	if got.DeleteProtect.IsUnknown() || got.DeleteProtect.ValueBool() {
		t.Errorf("delete_protect = %v, want false", got.DeleteProtect)
	}

	if got.InternetPayMode.IsUnknown() || got.InternetPayMode.ValueString() != cngwGatewayTestInternetPayMod {
		t.Errorf("internet_pay_mode = %v, want %q", got.InternetPayMode, cngwGatewayTestInternetPayMod)
	}
}

// TestCngwCloudNativeAPIGatewayCreateEmptyId verifies that Create fails loudly
// when the API returns no gateway id.
func TestCngwCloudNativeAPIGatewayCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwGatewayTestContext(t)
	cngwClient := patchCngwGatewaySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGateway", func(req *cngwv20230418.CreateCloudNativeAPIGatewayRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewayResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayResponseParams{
			Result:    &cngwv20230418.CreateCloudNativeAPIGatewayResult{},
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwGatewayTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwGatewayTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty gateway id")
	}
}

// TestCngwCloudNativeAPIGatewayCreateApiError verifies API failures surface as
// errors.
func TestCngwCloudNativeAPIGatewayCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwGatewayTestContext(t)
	cngwClient := patchCngwGatewaySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGateway", func(req *cngwv20230418.CreateCloudNativeAPIGatewayRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwGatewayTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cngwGatewayTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwCloudNativeAPIGatewayReadSuccess verifies Read refreshes the
// cloud-owned fields and keeps create-only attributes from the state.
func TestCngwCloudNativeAPIGatewayReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwGatewayTestContext(t)
	cngwClient := patchCngwGatewaySdkClient(patches, ctx.client)

	var gotGatewayId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGateway", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayResponse, error) {
		gotGatewayId = *req.GatewayId
		item := cngwGatewayTestItem()
		item.Name = cngwGatewayTestStr(cngwGatewayTestCloudName)
		item.Description = cngwGatewayTestStr(cngwGatewayTestCloudDesc)

		return &cngwv20230418.DescribeCloudNativeAPIGatewayResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayResponseParams{
			Result:    item,
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwGatewayTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwGatewayTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwGatewayTestId {
		t.Errorf("Describe called with gateway_id %q, want %q", gotGatewayId, cngwGatewayTestId)
	}

	var got svcngw.CngwCloudNativeAPIGatewayResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Name.ValueString() != cngwGatewayTestCloudName {
		t.Errorf("name = %q, want the cloud value %q", got.Name.ValueString(), cngwGatewayTestCloudName)
	}

	if got.Description.ValueString() != cngwGatewayTestCloudDesc {
		t.Errorf("description = %q, want the cloud value %q", got.Description.ValueString(), cngwGatewayTestCloudDesc)
	}

	if got.Type.ValueString() != cngwGatewayTestType {
		t.Errorf("type = %q, want the state value %q", got.Type.ValueString(), cngwGatewayTestType)
	}

	if got.GatewayVersion.ValueString() != cngwGatewayTestVersion {
		t.Errorf("gateway_version = %q, want the state value %q", got.GatewayVersion.ValueString(), cngwGatewayTestVersion)
	}
}

// TestCngwCloudNativeAPIGatewayReadNotFound verifies that a nil describe result
// drops the resource from state (confirmed not-found).
func TestCngwCloudNativeAPIGatewayReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwGatewayTestContext(t)
	cngwClient := patchCngwGatewaySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGateway", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayResponseParams{
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwGatewayTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwGatewayTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}

	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the gateway is confirmed gone")
	}
}

// TestCngwCloudNativeAPIGatewayReadApiError verifies a transport failure
// surfaces as an error diagnostic and keeps the resource in state.
func TestCngwCloudNativeAPIGatewayReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwGatewayTestContext(t)
	cngwClient := patchCngwGatewaySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGateway", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwGatewayTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwGatewayTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}

	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCngwCloudNativeAPIGatewayUpdateSuccess verifies Update sends the PLANNED
// value to the modify request, keeps every KNOWN planned value verbatim and
// resolves the UNKNOWN computed values from the read-back.
func TestCngwCloudNativeAPIGatewayUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwGatewayTestContext(t)
	cngwClient := patchCngwGatewaySdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGateway", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayResponseParams{
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGateway", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayResponse, error) {
		normalized := cngwGatewayTestItem()
		normalized.Name = cngwGatewayTestStr(cngwGatewayTestCloudName)

		return &cngwv20230418.DescribeCloudNativeAPIGatewayResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayResponseParams{
			Result:    normalized,
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwGatewayTestModel()
	plannedModel.Name = types.StringValue(cngwGatewayTestRenamedName)
	plannedModel.Description = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwGatewayTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwGatewayTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGateway request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwGatewayTestId {
		t.Errorf("update request gateway_id = %v, want %q", captured.GatewayId, cngwGatewayTestId)
	}

	if captured.Name == nil || *captured.Name != cngwGatewayTestRenamedName {
		t.Errorf("update request name = %v, want the planned %q", captured.Name, cngwGatewayTestRenamedName)
	}

	if captured.Description != nil {
		t.Errorf("update request description = %v, want nil for an unknown planned value", captured.Description)
	}

	if captured.DeleteProtect == nil || *captured.DeleteProtect {
		t.Errorf("update request delete_protect = %v, want false", captured.DeleteProtect)
	}

	if captured.InternetPayMode == nil || *captured.InternetPayMode != cngwGatewayTestInternetPayMod {
		t.Errorf("update request internet_pay_mode = %v, want %q", captured.InternetPayMode, cngwGatewayTestInternetPayMod)
	}

	var got svcngw.CngwCloudNativeAPIGatewayResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Name.ValueString() != cngwGatewayTestRenamedName {
		t.Errorf("name = %q, want the planned value %q (never the diverging cloud value)", got.Name.ValueString(), cngwGatewayTestRenamedName)
	}

	if got.Description.IsUnknown() || got.Description.ValueString() != cngwGatewayTestDescription {
		t.Errorf("description = %v, want the read-back value %q", got.Description, cngwGatewayTestDescription)
	}
}

// TestCngwCloudNativeAPIGatewayUpdateNoChange verifies that a plan which
// differs from the state only in unknown computed values calls NO write API.
func TestCngwCloudNativeAPIGatewayUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwGatewayTestContext(t)
	cngwClient := patchCngwGatewaySdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGateway", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGateway", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayResponseParams{
			Result:    cngwGatewayTestItem(),
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwGatewayTestModel()
	plannedModel.Description = types.StringUnknown()
	plannedModel.EnableCls = types.BoolUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwGatewayTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwGatewayTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if modifyCalls != 0 {
		t.Errorf("ModifyCloudNativeAPIGateway was called %d time(s) for a no-change plan", modifyCalls)
	}
}

// TestCngwCloudNativeAPIGatewayDeleteSuccess verifies Delete sends the delete
// request with the tracked gateway id.
func TestCngwCloudNativeAPIGatewayDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwGatewayTestContext(t)
	cngwClient := patchCngwGatewaySdkClient(patches, ctx.client)

	var captured *cngwv20230418.DeleteCloudNativeAPIGatewayRequest
	patches.ApplyMethodFunc(cngwClient, "DeleteCloudNativeAPIGateway", func(req *cngwv20230418.DeleteCloudNativeAPIGatewayRequest) (*cngwv20230418.DeleteCloudNativeAPIGatewayResponse, error) {
		captured = req

		return &cngwv20230418.DeleteCloudNativeAPIGatewayResponse{Response: &cngwv20230418.DeleteCloudNativeAPIGatewayResponseParams{
			Result:    &cngwv20230418.DeleteCloudNativeAPIGatewayResult{GatewayId: cngwGatewayTestStr(cngwGatewayTestId)},
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwGatewayTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteCloudNativeAPIGateway request is nil")
	}

	if captured.GatewayId == nil || *captured.GatewayId != cngwGatewayTestId {
		t.Errorf("delete request gateway_id = %v, want %q", captured.GatewayId, cngwGatewayTestId)
	}
}

// TestCngwCloudNativeAPIGatewayCreateWaitTimeout verifies Create fails when the
// gateway never reaches the Running state before the create timeout elapses.
func TestCngwCloudNativeAPIGatewayCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwGatewayTestContext(t)
	cngwClient := patchCngwGatewaySdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGateway", func(req *cngwv20230418.CreateCloudNativeAPIGatewayRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewayResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayResponseParams{
			Result: &cngwv20230418.CreateCloudNativeAPIGatewayResult{
				GatewayId: cngwGatewayTestStr(cngwGatewayTestId),
				Status:    cngwGatewayTestStr("Creating"),
			},
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGateway", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayResponse, error) {
		creating := cngwGatewayTestItem()
		creating.Status = cngwGatewayTestStr("Creating")

		return &cngwv20230418.DescribeCloudNativeAPIGatewayResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayResponseParams{
			Result:    creating,
			RequestId: cngwGatewayTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwGatewayTestModel()
	model.Id = types.StringNull()
	model.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(cngwGatewayTestTimeoutsAttrTypes(), map[string]attr.Value{"create": types.StringValue("1s")})}

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cngwGatewayTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the gateway never reaches the Running state")
	}
}
