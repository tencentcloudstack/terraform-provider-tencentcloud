package csip_test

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
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcsip "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/csip"
)

const (
	csipSplunkDeliveryTestHecIp          = "10.0.0.1"
	csipSplunkDeliveryTestHecToken       = "tf-example-hec-token"
	csipSplunkDeliveryTestProduct        = "csip_soc"
	csipSplunkDeliveryTestLogCategory    = "alert_center"
	csipSplunkDeliveryTestInstanceId     = "51c9f8a8-fa87-4b62-98d8-06103154d84b"
	csipSplunkDeliveryTestMemberId       = "mem-example0001"
	csipSplunkDeliveryTestImportedId     = "imported-id"
	csipSplunkDeliveryTestDeliveryStatus = int64(1)
)

func csipSplunkDeliveryTestStr(v string) *string { return &v }

func csipSplunkDeliveryTestInt64(v int64) *int64 { return &v }

// csipSplunkDeliveryTestSplunkConfig builds the Splunk config the cloud
// reports.
func csipSplunkDeliveryTestSplunkConfig() *csipv20221121.LogAnalysisSplunkConfig {
	return &csipv20221121.LogAnalysisSplunkConfig{
		NetworkType:   csipSplunkDeliveryTestInt64(1),
		ServiceType:   csipSplunkDeliveryTestInt64(2),
		HECIp:         csipSplunkDeliveryTestStr(csipSplunkDeliveryTestHecIp),
		HECPort:       csipSplunkDeliveryTestInt64(8088),
		HECToken:      csipSplunkDeliveryTestStr(csipSplunkDeliveryTestHecToken),
		IndexName:     csipSplunkDeliveryTestStr("csip_soc"),
		SPLUNKUin:     csipSplunkDeliveryTestStr("100000000001"),
		Region:        csipSplunkDeliveryTestStr("ap-guangzhou"),
		AuthType:      csipSplunkDeliveryTestInt64(1),
		EnableIndexer: csipSplunkDeliveryTestInt64(1),
	}
}

// csipSplunkDeliveryTestDeliveryConfigs builds the delivery configs the cloud
// reports.
func csipSplunkDeliveryTestDeliveryConfigs() []*csipv20221121.LogAnalysisDeliveryConfig {
	return []*csipv20221121.LogAnalysisDeliveryConfig{
		{
			Product:        csipSplunkDeliveryTestStr(csipSplunkDeliveryTestProduct),
			LogCategory:    csipSplunkDeliveryTestStr(csipSplunkDeliveryTestLogCategory),
			Switch:         csipSplunkDeliveryTestInt64(1),
			InstanceId:     csipSplunkDeliveryTestStr(csipSplunkDeliveryTestInstanceId),
			DeliveryStatus: csipSplunkDeliveryTestInt64(csipSplunkDeliveryTestDeliveryStatus),
		},
	}
}

// csipSplunkDeliveryTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an EXPLICIT TYPED null value.
func csipSplunkDeliveryTestModel() svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel {
	return svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel{
		Id: types.StringValue(csipSplunkDeliveryTestImportedId),
		SplunkConfig: types.ObjectValueMust(svcsip.CsipLogAnalysisSplunkDeliveryConfigSplunkConfigAttrTypes(), map[string]attr.Value{
			"network_type":    types.Int64Value(1),
			"service_type":    types.Int64Value(2),
			"hec_ip":          types.StringValue(csipSplunkDeliveryTestHecIp),
			"hec_port":        types.Int64Value(8088),
			"hec_token":       types.StringValue(csipSplunkDeliveryTestHecToken),
			"custom_uri":      types.StringNull(),
			"source_type":     types.StringNull(),
			"index_name":      types.StringValue("csip_soc"),
			"splunk_uin":      types.StringValue("100000000001"),
			"region":          types.StringValue("ap-guangzhou"),
			"zone":            types.StringNull(),
			"az":              types.StringNull(),
			"vpc_id":          types.StringNull(),
			"instance_status": types.Int64Null(),
			"auth_type":       types.Int64Value(1),
			"enable_indexer":  types.Int64Value(1),
			"source":          types.StringNull(),
		}),
		DeliveryConfigs: types.ListValueMust(types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisSplunkDeliveryConfigDeliveryConfigAttrTypes()}, []attr.Value{
			types.ObjectValueMust(svcsip.CsipLogAnalysisSplunkDeliveryConfigDeliveryConfigAttrTypes(), map[string]attr.Value{
				"product":             types.StringValue(csipSplunkDeliveryTestProduct),
				"log_category":        types.StringValue(csipSplunkDeliveryTestLogCategory),
				"switch":              types.Int64Value(1),
				"topic_name":          types.StringNull(),
				"instance_id":         types.StringValue(csipSplunkDeliveryTestInstanceId),
				"log_sub_category":    types.ListNull(types.StringType),
				"is_all_sub_category": types.Int64Null(),
				"topic_id":            types.StringNull(),
				"region":              types.StringNull(),
				"logset_name":         types.StringNull(),
				"logset_id":           types.StringNull(),
				"uin":                 types.ListNull(types.StringType),
				"member_id":           types.ListNull(types.StringType),
				"delivery_status":     types.Int64Null(),
				"error_info":          types.StringNull(),
				"update_time":         types.StringNull(),
				"app_id":              types.ListNull(types.StringType),
			}),
		}),
		MemberId:     types.ListValueMust(types.StringType, []attr.Value{types.StringValue(csipSplunkDeliveryTestMemberId)}),
		SourceAppIds: types.ListNull(types.Int64Type),
	}
}

// csipSplunkDeliveryTestCreatePlan is the plan of a real CREATE: the Computed
// id and the Optional+Computed source_app_ids are UNKNOWN there.
func csipSplunkDeliveryTestCreatePlan() svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel {
	m := csipSplunkDeliveryTestModel()
	m.Id = types.StringUnknown()
	m.SourceAppIds = types.ListUnknown(types.Int64Type)

	return m
}

// csipSplunkDeliveryTestUpdatePlan is the plan of a real UPDATE: the Computed
// id keeps its prior state value and the omitted Optional+Computed attributes
// are planned UNKNOWN (no UseStateForUnknown by default).
func csipSplunkDeliveryTestUpdatePlan() svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel {
	m := csipSplunkDeliveryTestModel()
	m.SourceAppIds = types.ListUnknown(types.Int64Type)

	return m
}

// patchCsipSplunkDeliverySdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCsipSplunkDeliverySdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipSplunkDeliveryDescribe stubs the describe API with the given config
// object and delivery configs (nil config and empty list = the cloud answers
// without any configuration, which the service layer turns into
// fwHelper.ErrNotFound).
func stubCsipSplunkDeliveryDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client, config *csipv20221121.LogAnalysisSplunkConfig, deliveryConfigs []*csipv20221121.LogAnalysisDeliveryConfig) {
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisSplunkDelivery", func(request *csipv20221121.DescribeLogAnalysisSplunkDeliveryRequest) (*csipv20221121.DescribeLogAnalysisSplunkDeliveryResponse, error) {
		return &csipv20221121.DescribeLogAnalysisSplunkDeliveryResponse{Response: &csipv20221121.DescribeLogAnalysisSplunkDeliveryResponseParams{
			SPLUNKConfig:    config,
			DeliveryConfigs: deliveryConfigs,
			SourceAppIds:    []*int64{csipSplunkDeliveryTestInt64(260199972)},
			RequestId:       csipSplunkDeliveryTestStr("fake-request-id"),
		}}, nil
	})
}

// stubCsipSplunkDeliveryModify stubs the write API and captures its request.
func stubCsipSplunkDeliveryModify(patches *gomonkey.Patches, csipClient *csipv20221121.Client, captured **csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigRequest) {
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisSplunkDeliveryConfig", func(request *csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigRequest) (*csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigResponse, error) {
		*captured = request

		return &csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigResponse{Response: &csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigResponseParams{
			RequestId: csipSplunkDeliveryTestStr("fake-request-id"),
		}}, nil
	})
}

// csipSplunkDeliveryTestContext wires the resource to a configured client.
type csipSplunkDeliveryTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipSplunkDeliveryTestContext(t *testing.T) *csipSplunkDeliveryTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipLogAnalysisSplunkDeliveryConfigResource()
	configured, ok := res.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithConfigure")
	}

	var configureResp resource.ConfigureResponse
	configured.Configure(
		context.Background(),
		resource.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: client}},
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

	return &csipSplunkDeliveryTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipSplunkDeliveryTestContext) plan(t *testing.T, m svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipSplunkDeliveryTestContext) state(t *testing.T, m svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCsipSplunkDeliverySchemaHasNoLocator verifies a form-B configuration
// exposes no locator attribute (its APIs take none).
func TestCsipSplunkDeliverySchemaHasNoLocator(t *testing.T) {
	ctx := newCsipSplunkDeliveryTestContext(t)

	if _, ok := ctx.schema.Attributes["instance_id"]; ok {
		t.Error("a form-B config must not declare a locator attribute")
	}

	if _, ok := ctx.schema.Attributes["id"]; !ok {
		t.Error("the id attribute is missing")
	}

	splunkConfig, ok := ctx.schema.Attributes["splunk_config"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatal("splunk_config should be a SingleNestedAttribute")
	}

	if !splunkConfig.Optional || !splunkConfig.Computed {
		t.Error("splunk_config should be Optional+Computed")
	}

	hecToken, ok := splunkConfig.Attributes["hec_token"].(schema.StringAttribute)
	if !ok {
		t.Fatal("hec_token should be a StringAttribute")
	}

	if !hecToken.Sensitive {
		t.Error("hec_token should be sensitive")
	}
}

// TestCsipSplunkDeliveryCreateSuccess verifies Create mints the state id with
// fwHelper.BuildToken(), sends the configuration through the write API and
// records the cloud-reported values.
func TestCsipSplunkDeliveryCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSplunkDeliveryTestContext(t)
	csipClient := patchCsipSplunkDeliverySdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigRequest
	stubCsipSplunkDeliveryModify(patches, csipClient, &captured)
	// an untouched account: the first describe answers without any
	// configuration (no pre-create warning), the post-write read-back reports
	// the saved configuration.
	describeCalls := 0
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisSplunkDelivery", func(request *csipv20221121.DescribeLogAnalysisSplunkDeliveryRequest) (*csipv20221121.DescribeLogAnalysisSplunkDeliveryResponse, error) {
		describeCalls++
		if describeCalls == 1 {
			return &csipv20221121.DescribeLogAnalysisSplunkDeliveryResponse{Response: &csipv20221121.DescribeLogAnalysisSplunkDeliveryResponseParams{
				RequestId: csipSplunkDeliveryTestStr("fake-request-id"),
			}}, nil
		}

		return &csipv20221121.DescribeLogAnalysisSplunkDeliveryResponse{Response: &csipv20221121.DescribeLogAnalysisSplunkDeliveryResponseParams{
			SPLUNKConfig:    csipSplunkDeliveryTestSplunkConfig(),
			DeliveryConfigs: csipSplunkDeliveryTestDeliveryConfigs(),
			SourceAppIds:    []*int64{csipSplunkDeliveryTestInt64(260199972)},
			RequestId:       csipSplunkDeliveryTestStr("fake-request-id"),
		}}, nil
	})

	model := csipSplunkDeliveryTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if createResp.Diagnostics.WarningsCount() != 0 {
		t.Errorf("Create warned on an untracked configuration: %v", createResp.Diagnostics.Warnings())
	}

	if captured == nil {
		t.Fatal("ModifyLogAnalysisSplunkDeliveryConfig request is nil")
	}

	if captured.SPLUNKConfig == nil || captured.SPLUNKConfig.HECIp == nil || *captured.SPLUNKConfig.HECIp != csipSplunkDeliveryTestHecIp {
		t.Errorf("request splunk config = %+v, want hec_ip %q", captured.SPLUNKConfig, csipSplunkDeliveryTestHecIp)
	}

	if len(captured.DeliveryConfigs) != 1 || *captured.DeliveryConfigs[0].Product != csipSplunkDeliveryTestProduct {
		t.Errorf("request delivery configs = %+v, want one %q element", captured.DeliveryConfigs, csipSplunkDeliveryTestProduct)
	}

	if len(captured.MemberId) != 1 || *captured.MemberId[0] != csipSplunkDeliveryTestMemberId {
		t.Errorf("request member id = %+v, want %q", captured.MemberId, csipSplunkDeliveryTestMemberId)
	}

	var got svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	// The id is an opaque provider-minted token (fwHelper.BuildToken encodes 16
	// random bytes as base64 -> 24 characters): assert its shape, never its
	// value.
	minted := got.Id.ValueString()
	if len(minted) != 24 {
		t.Errorf("id = %q, want a 24-character provider-minted token", minted)
	}

	if minted == csipSplunkDeliveryTestImportedId {
		t.Error("id must be minted by Create, not copied from the plan")
	}

	if got.SourceAppIds.IsUnknown() || got.SourceAppIds.IsNull() {
		t.Error("source_app_ids must be resolved to a known value after apply")
	}
}

// TestCsipSplunkDeliveryCreateWarnsWhenTouched verifies the pre-create check
// warns (without failing) when the configuration already exists.
func TestCsipSplunkDeliveryCreateWarnsWhenTouched(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSplunkDeliveryTestContext(t)
	csipClient := patchCsipSplunkDeliverySdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigRequest
	stubCsipSplunkDeliveryModify(patches, csipClient, &captured)
	stubCsipSplunkDeliveryDescribe(patches, csipClient, csipSplunkDeliveryTestSplunkConfig(), csipSplunkDeliveryTestDeliveryConfigs())

	model := csipSplunkDeliveryTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create must warn, not fail: %v", createResp.Diagnostics.Errors())
	}

	if createResp.Diagnostics.WarningsCount() == 0 {
		t.Error("Create must warn when the configuration already exists")
	}
}

// TestCsipSplunkDeliveryCreateApiError verifies a write failure surfaces as an
// error diagnostic.
func TestCsipSplunkDeliveryCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSplunkDeliveryTestContext(t)
	csipClient := patchCsipSplunkDeliverySdkClient(patches, ctx.client)
	stubCsipSplunkDeliveryDescribe(patches, csipClient, csipSplunkDeliveryTestSplunkConfig(), csipSplunkDeliveryTestDeliveryConfigs())
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisSplunkDeliveryConfig", func(request *csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigRequest) (*csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := csipSplunkDeliveryTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipSplunkDeliveryReadSuccess verifies Read needs no id-derived request
// field and fills an imported (all-null) object from the cloud.
func TestCsipSplunkDeliveryReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSplunkDeliveryTestContext(t)
	csipClient := patchCsipSplunkDeliverySdkClient(patches, ctx.client)
	stubCsipSplunkDeliveryDescribe(patches, csipClient, csipSplunkDeliveryTestSplunkConfig(), csipSplunkDeliveryTestDeliveryConfigs())

	imported := csipSplunkDeliveryTestModel()
	imported.SplunkConfig = types.ObjectNull(svcsip.CsipLogAnalysisSplunkDeliveryConfigSplunkConfigAttrTypes())
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Id.ValueString() != csipSplunkDeliveryTestImportedId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipSplunkDeliveryTestImportedId)
	}

	hecIp, _ := got.SplunkConfig.Attributes()["hec_ip"].(types.String)
	if hecIp.ValueString() != csipSplunkDeliveryTestHecIp {
		t.Errorf("hec_ip = %q, want the cloud value %q", hecIp.ValueString(), csipSplunkDeliveryTestHecIp)
	}
}

// TestCsipSplunkDeliveryReadRecordsDrift verifies Read records the CLOUD value
// when it differs from the state.
func TestCsipSplunkDeliveryReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSplunkDeliveryTestContext(t)
	csipClient := patchCsipSplunkDeliverySdkClient(patches, ctx.client)

	drifted := csipSplunkDeliveryTestSplunkConfig()
	drifted.HECIp = csipSplunkDeliveryTestStr("10.0.0.9")
	stubCsipSplunkDeliveryDescribe(patches, csipClient, drifted, csipSplunkDeliveryTestDeliveryConfigs())

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipSplunkDeliveryTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipSplunkDeliveryTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	hecIp, _ := got.SplunkConfig.Attributes()["hec_ip"].(types.String)
	if hecIp.ValueString() != "10.0.0.9" {
		t.Errorf("hec_ip = %q, want the drifted cloud value %q", hecIp.ValueString(), "10.0.0.9")
	}
}

// TestCsipSplunkDeliveryReadNotFound verifies that a describe answer without
// any configuration (fwHelper.ErrNotFound) drops the resource from state.
func TestCsipSplunkDeliveryReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSplunkDeliveryTestContext(t)
	csipClient := patchCsipSplunkDeliverySdkClient(patches, ctx.client)
	stubCsipSplunkDeliveryDescribe(patches, csipClient, nil, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipSplunkDeliveryTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipSplunkDeliveryTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}

	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCsipSplunkDeliveryReadApiError verifies a describe failure surfaces as an
// error diagnostic and keeps the state.
func TestCsipSplunkDeliveryReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSplunkDeliveryTestContext(t)
	csipClient := patchCsipSplunkDeliverySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisSplunkDelivery", func(request *csipv20221121.DescribeLogAnalysisSplunkDeliveryRequest) (*csipv20221121.DescribeLogAnalysisSplunkDeliveryResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, csipSplunkDeliveryTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, csipSplunkDeliveryTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCsipSplunkDeliveryUpdateSuccess verifies Update shares the write path and
// keeps the id of the existing state — never mints a new one.
func TestCsipSplunkDeliveryUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSplunkDeliveryTestContext(t)
	csipClient := patchCsipSplunkDeliverySdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigRequest
	stubCsipSplunkDeliveryModify(patches, csipClient, &captured)
	stubCsipSplunkDeliveryDescribe(patches, csipClient, csipSplunkDeliveryTestSplunkConfig(), csipSplunkDeliveryTestDeliveryConfigs())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipSplunkDeliveryTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, csipSplunkDeliveryTestUpdatePlan()),
			State: ctx.state(t, csipSplunkDeliveryTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLogAnalysisSplunkDeliveryConfig request is nil")
	}

	var got svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Id.ValueString() != csipSplunkDeliveryTestImportedId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipSplunkDeliveryTestImportedId)
	}
}

// TestCsipSplunkDeliveryUpdateKeepsPlannedValues verifies the apply path keeps
// every KNOWN planned value verbatim even when the read-back reports a
// different one (plan-equality).
func TestCsipSplunkDeliveryUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSplunkDeliveryTestContext(t)
	csipClient := patchCsipSplunkDeliverySdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigRequest
	stubCsipSplunkDeliveryModify(patches, csipClient, &captured)

	normalized := csipSplunkDeliveryTestSplunkConfig()
	normalized.HECIp = csipSplunkDeliveryTestStr("10.0.0.99")
	stubCsipSplunkDeliveryDescribe(patches, csipClient, normalized, csipSplunkDeliveryTestDeliveryConfigs())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipSplunkDeliveryTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, csipSplunkDeliveryTestUpdatePlan()),
			State: ctx.state(t, csipSplunkDeliveryTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	hecIp, _ := got.SplunkConfig.Attributes()["hec_ip"].(types.String)
	if hecIp.ValueString() != csipSplunkDeliveryTestHecIp {
		t.Errorf("hec_ip = %q, want the planned value %q (never the diverging cloud value)", hecIp.ValueString(), csipSplunkDeliveryTestHecIp)
	}
}

// TestCsipSplunkDeliveryApplyKeepsOmittedLeafNull verifies the "previous NULL"
// branch of the apply merge: a nested leaf the practitioner did not configure
// is planned as NULL and must stay NULL even when the cloud reports a value.
func TestCsipSplunkDeliveryApplyKeepsOmittedLeafNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipSplunkDeliveryTestContext(t)
	csipClient := patchCsipSplunkDeliverySdkClient(patches, ctx.client)

	var captured *csipv20221121.ModifyLogAnalysisSplunkDeliveryConfigRequest
	stubCsipSplunkDeliveryModify(patches, csipClient, &captured)
	stubCsipSplunkDeliveryDescribe(patches, csipClient, csipSplunkDeliveryTestSplunkConfig(), csipSplunkDeliveryTestDeliveryConfigs())

	planned := csipSplunkDeliveryTestUpdatePlan()
	planned.SplunkConfig = types.ObjectValueMust(svcsip.CsipLogAnalysisSplunkDeliveryConfigSplunkConfigAttrTypes(), map[string]attr.Value{
		"network_type":    types.Int64Value(1),
		"service_type":    types.Int64Value(2),
		"hec_ip":          types.StringValue(csipSplunkDeliveryTestHecIp),
		"hec_port":        types.Int64Value(8088),
		"hec_token":       types.StringValue(csipSplunkDeliveryTestHecToken),
		"custom_uri":      types.StringNull(),
		"source_type":     types.StringNull(),
		"index_name":      types.StringValue("csip_soc"),
		"splunk_uin":      types.StringValue("100000000001"),
		"region":          types.StringValue("ap-guangzhou"),
		"zone":            types.StringNull(),
		"az":              types.StringNull(),
		"vpc_id":          types.StringNull(),
		"instance_status": types.Int64Null(),
		"auth_type":       types.Int64Value(1),
		"enable_indexer":  types.Int64Value(1),
		"source":          types.StringNull(),
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, csipSplunkDeliveryTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, csipSplunkDeliveryTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil || captured.SPLUNKConfig == nil {
		t.Fatal("ModifyLogAnalysisSplunkDeliveryConfig request is nil")
	}

	if captured.SPLUNKConfig.CustomUri != nil {
		t.Errorf("custom_uri = %q, want it omitted from the request (planned null)", *captured.SPLUNKConfig.CustomUri)
	}

	var got svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if v, ok := got.SplunkConfig.Attributes()["custom_uri"]; !ok || !v.IsNull() {
		t.Errorf("custom_uri = %v, want it to stay null (planned null, never the cloud value)", v)
	}
}

// TestCsipSplunkDeliveryDeleteIsNoop verifies Delete calls no API: the
// account-level configuration is not reset by destroying the resource.
func TestCsipSplunkDeliveryDeleteIsNoop(t *testing.T) {
	ctx := newCsipSplunkDeliveryTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipSplunkDeliveryTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// importCsipSplunkDelivery drives ImportState with the given id and returns
// whether it failed plus the id written into state ("" when it failed).
func importCsipSplunkDelivery(t *testing.T, ctx *csipSplunkDeliveryTestContext, id string) (bool, string) {
	t.Helper()

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: id}, &resp)
	if resp.Diagnostics.HasError() {
		return true, ""
	}

	var got svcsip.CsipLogAnalysisSplunkDeliveryConfigResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCsipSplunkDeliveryImportAcceptsAnyNonEmptyId verifies the id of a form-B
// configuration carries no cloud meaning: any non-empty string is taken as-is.
func TestCsipSplunkDeliveryImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipSplunkDeliveryTestContext(t)

	for _, id := range []string{csipSplunkDeliveryTestImportedId, "default", "any-id-12345"} {
		failed, got := importCsipSplunkDelivery(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipSplunkDeliveryImportRejectsEmptyId verifies an empty or
// whitespace-only import id is rejected instead of landing in state.
func TestCsipSplunkDeliveryImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipSplunkDeliveryTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCsipSplunkDelivery(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
