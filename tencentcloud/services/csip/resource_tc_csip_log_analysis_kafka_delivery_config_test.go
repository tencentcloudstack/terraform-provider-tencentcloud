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
	csipLogAnalysisKafkaDeliveryConfigTestKafkaId    = "ckafka-ce80kte5"
	csipLogAnalysisKafkaDeliveryConfigTestKafkaName  = "csip-test-env"
	csipLogAnalysisKafkaDeliveryConfigTestProduct    = "csip_soc"
	csipLogAnalysisKafkaDeliveryConfigTestCategory   = "alert_center"
	csipLogAnalysisKafkaDeliveryConfigTestTopicId    = "topic-12345"
	csipLogAnalysisKafkaDeliveryConfigTestImportedId = "imported-id"
)

func csipLogAnalysisKafkaDeliveryConfigStr(v string) *string { return &v }

func csipLogAnalysisKafkaDeliveryConfigInt64(v int64) *int64 { return &v }

func csipLogAnalysisKafkaDeliveryConfigStrings(vs ...string) []*string {
	out := make([]*string, 0, len(vs))
	for _, v := range vs {
		value := v
		out = append(out, &value)
	}

	return out
}

// csipLogAnalysisKafkaDeliveryConfigTestKafkaConfig builds the Kafka access
// configuration the cloud reports.
func csipLogAnalysisKafkaDeliveryConfigTestKafkaConfig() *csipv20221121.KafkaConfigDetailV2 {
	return &csipv20221121.KafkaConfigDetailV2{
		KafkaName:      csipLogAnalysisKafkaDeliveryConfigStr(csipLogAnalysisKafkaDeliveryConfigTestKafkaName),
		KafkaId:        csipLogAnalysisKafkaDeliveryConfigStr(csipLogAnalysisKafkaDeliveryConfigTestKafkaId),
		AccessMethod:   csipLogAnalysisKafkaDeliveryConfigInt64(2),
		KafkaAddr:      csipLogAnalysisKafkaDeliveryConfigStr("21.204.240.3:9608"),
		HasPwd:         csipLogAnalysisKafkaDeliveryConfigInt64(1),
		EnableSSL:      csipLogAnalysisKafkaDeliveryConfigInt64(1),
		Region:         csipLogAnalysisKafkaDeliveryConfigStr("ap-guangzhou"),
		PasswordType:   csipLogAnalysisKafkaDeliveryConfigInt64(0),
		InstanceStatus: csipLogAnalysisKafkaDeliveryConfigInt64(1),
	}
}

// csipLogAnalysisKafkaDeliveryConfigTestCategories builds the delivery
// categories the cloud reports.
func csipLogAnalysisKafkaDeliveryConfigTestCategories() []*csipv20221121.LogAnalysisDeliveryCategory {
	return []*csipv20221121.LogAnalysisDeliveryCategory{
		{
			Product:        csipLogAnalysisKafkaDeliveryConfigStr(csipLogAnalysisKafkaDeliveryConfigTestProduct),
			LogCategory:    csipLogAnalysisKafkaDeliveryConfigStr(csipLogAnalysisKafkaDeliveryConfigTestCategory),
			Switch:         csipLogAnalysisKafkaDeliveryConfigInt64(1),
			DeliveryStatus: csipLogAnalysisKafkaDeliveryConfigInt64(1),
			RuleGroups: []*csipv20221121.LogAnalysisDeliveryRuleGroup{
				{
					LogSubCategory:   csipLogAnalysisKafkaDeliveryConfigStrings("nat_acl"),
					IsAllSubCategory: csipLogAnalysisKafkaDeliveryConfigInt64(0),
					Region:           csipLogAnalysisKafkaDeliveryConfigStr("ap-guangzhou"),
					TopicId:          csipLogAnalysisKafkaDeliveryConfigStr(csipLogAnalysisKafkaDeliveryConfigTestTopicId),
					TopicName:        csipLogAnalysisKafkaDeliveryConfigStr("gulu_Cloud_Firewall"),
					InstanceId:       csipLogAnalysisKafkaDeliveryConfigStr("cls-task-1"),
					DeliveryStatus:   csipLogAnalysisKafkaDeliveryConfigInt64(1),
					UpdateTime:       csipLogAnalysisKafkaDeliveryConfigStr("2024-01-01 00:00:00"),
				},
			},
		},
	}
}

// csipLogAnalysisKafkaDeliveryConfigTestKafkaConfigObject builds the planned
// kafka_config object.
func csipLogAnalysisKafkaDeliveryConfigTestKafkaConfigObject() types.Object {
	return types.ObjectValueMust(svcsip.CsipLogAnalysisKafkaDeliveryConfigKafkaConfigAttrTypes(), map[string]attr.Value{
		"kafka_name":      types.StringValue(csipLogAnalysisKafkaDeliveryConfigTestKafkaName),
		"kafka_id":        types.StringValue(csipLogAnalysisKafkaDeliveryConfigTestKafkaId),
		"access_method":   types.Int64Value(2),
		"kafka_addr":      types.StringValue("21.204.240.3:9608"),
		"user_name":       types.StringNull(),
		"has_pwd":         types.Int64Value(1),
		"password":        types.StringNull(),
		"enable_ssl":      types.Int64Value(1),
		"ckafka_uin":      types.StringNull(),
		"region":          types.StringValue("ap-guangzhou"),
		"band_width":      types.Int64Null(),
		"disk_size":       types.Int64Null(),
		"kafka_version":   types.StringNull(),
		"vpc_id":          types.StringNull(),
		"subnet_id":       types.StringNull(),
		"instance_status": types.Int64Null(),
		"password_type":   types.Int64Value(0),
	})
}

// csipLogAnalysisKafkaDeliveryConfigTestCategoriesList builds the planned
// delivery_categories list.
func csipLogAnalysisKafkaDeliveryConfigTestCategoriesList() types.List {
	return types.ListValueMust(
		types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisKafkaDeliveryConfigDeliveryCategoryAttrTypes()},
		[]attr.Value{
			types.ObjectValueMust(svcsip.CsipLogAnalysisKafkaDeliveryConfigDeliveryCategoryAttrTypes(), map[string]attr.Value{
				"product":         types.StringValue(csipLogAnalysisKafkaDeliveryConfigTestProduct),
				"log_category":    types.StringValue(csipLogAnalysisKafkaDeliveryConfigTestCategory),
				"switch":          types.Int64Value(1),
				"delivery_status": types.Int64Null(),
				"rule_groups": types.ListValueMust(
					types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisKafkaDeliveryConfigRuleGroupAttrTypes()},
					[]attr.Value{
						types.ObjectValueMust(svcsip.CsipLogAnalysisKafkaDeliveryConfigRuleGroupAttrTypes(), map[string]attr.Value{
							"log_sub_category":    types.ListValueMust(types.StringType, []attr.Value{types.StringValue("nat_acl")}),
							"is_all_sub_category": types.Int64Value(0),
							"region":              types.StringValue("ap-guangzhou"),
							"logset_id":           types.StringNull(),
							"logset_name":         types.StringNull(),
							"topic_id":            types.StringValue(csipLogAnalysisKafkaDeliveryConfigTestTopicId),
							"topic_name":          types.StringValue("gulu_Cloud_Firewall"),
							"instance_id":         types.StringNull(),
							"delivery_status":     types.Int64Null(),
							"error_info":          types.StringNull(),
							"update_time":         types.StringNull(),
						}),
					},
				),
			}),
		},
	)
}

// csipLogAnalysisKafkaDeliveryConfigTestModel builds the terraform model used
// for plan/state. Every unset attribute carries an explicit typed null.
func csipLogAnalysisKafkaDeliveryConfigTestModel() svcsip.CsipLogAnalysisKafkaDeliveryConfigResourceModel {
	return svcsip.CsipLogAnalysisKafkaDeliveryConfigResourceModel{
		Id:                 types.StringValue(csipLogAnalysisKafkaDeliveryConfigTestImportedId),
		MemberId:           types.ListNull(types.StringType),
		SourceAppIds:       types.ListNull(types.Int64Type),
		KafkaConfig:        csipLogAnalysisKafkaDeliveryConfigTestKafkaConfigObject(),
		DeliveryCategories: csipLogAnalysisKafkaDeliveryConfigTestCategoriesList(),
	}
}

// csipLogAnalysisKafkaDeliveryConfigTestCreatePlan is the plan of a real CREATE:
// the Computed id and the Computed source_app_ids are unknown there.
func csipLogAnalysisKafkaDeliveryConfigTestCreatePlan() svcsip.CsipLogAnalysisKafkaDeliveryConfigResourceModel {
	m := csipLogAnalysisKafkaDeliveryConfigTestModel()
	m.Id = types.StringUnknown()
	m.SourceAppIds = types.ListUnknown(types.Int64Type)

	return m
}

// csipLogAnalysisKafkaDeliveryConfigTestContext wires the resource to a
// configured client.
type csipLogAnalysisKafkaDeliveryConfigTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCsipLogAnalysisKafkaDeliveryConfigTestContext(t *testing.T) *csipLogAnalysisKafkaDeliveryConfigTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcsip.NewCsipLogAnalysisKafkaDeliveryConfigResource()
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

	return &csipLogAnalysisKafkaDeliveryConfigTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *csipLogAnalysisKafkaDeliveryConfigTestContext) plan(t *testing.T, m svcsip.CsipLogAnalysisKafkaDeliveryConfigResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *csipLogAnalysisKafkaDeliveryConfigTestContext) state(t *testing.T, m svcsip.CsipLogAnalysisKafkaDeliveryConfigResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

func patchCsipLogAnalysisKafkaDeliveryConfigSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	return csipClient
}

// stubCsipLogAnalysisKafkaDeliveryConfigDescribe stubs the singleton describe
// API. When withConfig is false the response carries neither a Kafka config nor
// delivery categories, which the service layer turns into fwHelper.ErrNotFound.
func stubCsipLogAnalysisKafkaDeliveryConfigDescribe(patches *gomonkey.Patches, csipClient *csipv20221121.Client, withConfig bool) {
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaDelivery", func(request *csipv20221121.DescribeLogAnalysisKafkaDeliveryRequest) (*csipv20221121.DescribeLogAnalysisKafkaDeliveryResponse, error) {
		params := &csipv20221121.DescribeLogAnalysisKafkaDeliveryResponseParams{
			RequestId: csipLogAnalysisKafkaDeliveryConfigStr("fake-request-id"),
		}
		if withConfig {
			params.KafkaConfig = csipLogAnalysisKafkaDeliveryConfigTestKafkaConfig()
			params.DeliveryCategories = csipLogAnalysisKafkaDeliveryConfigTestCategories()
			params.SourceAppIds = []*int64{csipLogAnalysisKafkaDeliveryConfigInt64(260199972)}
		}

		return &csipv20221121.DescribeLogAnalysisKafkaDeliveryResponse{Response: params}, nil
	})
}

func stubCsipLogAnalysisKafkaDeliveryConfigWrites(patches *gomonkey.Patches, csipClient *csipv20221121.Client, capturedConfig **csipv20221121.ModifyLogAnalysisKafkaDeliveryConfigRequest, capturedDetail **csipv20221121.ModifyLogAnalysisKafkaDeliveryDetailRequest) {
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisKafkaDeliveryConfig", func(request *csipv20221121.ModifyLogAnalysisKafkaDeliveryConfigRequest) (*csipv20221121.ModifyLogAnalysisKafkaDeliveryConfigResponse, error) {
		if capturedConfig != nil {
			*capturedConfig = request
		}

		return &csipv20221121.ModifyLogAnalysisKafkaDeliveryConfigResponse{Response: &csipv20221121.ModifyLogAnalysisKafkaDeliveryConfigResponseParams{
			RequestId: csipLogAnalysisKafkaDeliveryConfigStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisKafkaDeliveryDetail", func(request *csipv20221121.ModifyLogAnalysisKafkaDeliveryDetailRequest) (*csipv20221121.ModifyLogAnalysisKafkaDeliveryDetailResponse, error) {
		if capturedDetail != nil {
			*capturedDetail = request
		}

		return &csipv20221121.ModifyLogAnalysisKafkaDeliveryDetailResponse{Response: &csipv20221121.ModifyLogAnalysisKafkaDeliveryDetailResponseParams{
			RequestId: csipLogAnalysisKafkaDeliveryConfigStr("fake-request-id"),
		}}, nil
	})
}

// TestCsipLogAnalysisKafkaDeliveryConfigSchemaHasNoLocator verifies a form-B
// configuration exposes no locator attribute.
func TestCsipLogAnalysisKafkaDeliveryConfigSchemaHasNoLocator(t *testing.T) {
	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)

	if _, ok := ctx.schema.Attributes["instance_id"]; ok {
		t.Error("a form-B config must not declare a locator attribute")
	}
	if _, ok := ctx.schema.Attributes["id"]; !ok {
		t.Error("the id attribute is missing")
	}
	if _, ok := ctx.schema.Attributes["kafka_config"]; !ok {
		t.Error("the kafka_config attribute is missing")
	}
	if _, ok := ctx.schema.Attributes["delivery_categories"]; !ok {
		t.Error("the delivery_categories attribute is missing")
	}
}

// TestCsipLogAnalysisKafkaDeliveryConfigCreateSuccess verifies Create mints the
// state id with fwHelper.BuildToken(), sends the configuration through both
// write APIs and records the cloud-reported values.
func TestCsipLogAnalysisKafkaDeliveryConfigCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)
	csipClient := patchCsipLogAnalysisKafkaDeliveryConfigSdkClient(patches, ctx.client)

	var (
		capturedConfig *csipv20221121.ModifyLogAnalysisKafkaDeliveryConfigRequest
		capturedDetail *csipv20221121.ModifyLogAnalysisKafkaDeliveryDetailRequest
	)
	stubCsipLogAnalysisKafkaDeliveryConfigWrites(patches, csipClient, &capturedConfig, &capturedDetail)
	// The pre-create describe answers without any configuration (nothing on the
	// cloud yet => no warning); the post-write read-back answers with the
	// configuration that was just written.
	describeCalls := 0
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaDelivery", func(request *csipv20221121.DescribeLogAnalysisKafkaDeliveryRequest) (*csipv20221121.DescribeLogAnalysisKafkaDeliveryResponse, error) {
		describeCalls++
		params := &csipv20221121.DescribeLogAnalysisKafkaDeliveryResponseParams{
			RequestId: csipLogAnalysisKafkaDeliveryConfigStr("fake-request-id"),
		}
		if describeCalls > 1 {
			params.KafkaConfig = csipLogAnalysisKafkaDeliveryConfigTestKafkaConfig()
			params.DeliveryCategories = csipLogAnalysisKafkaDeliveryConfigTestCategories()
			params.SourceAppIds = []*int64{csipLogAnalysisKafkaDeliveryConfigInt64(260199972)}
		}

		return &csipv20221121.DescribeLogAnalysisKafkaDeliveryResponse{Response: params}, nil
	})

	model := csipLogAnalysisKafkaDeliveryConfigTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}
	if createResp.Diagnostics.WarningsCount() != 0 {
		t.Errorf("Create warned even though the configuration exists: %v", createResp.Diagnostics.Warnings())
	}

	if capturedConfig == nil {
		t.Fatal("ModifyLogAnalysisKafkaDeliveryConfig request is nil")
	}
	if capturedConfig.KafkaConfig == nil || capturedConfig.KafkaConfig.KafkaId == nil ||
		*capturedConfig.KafkaConfig.KafkaId != csipLogAnalysisKafkaDeliveryConfigTestKafkaId {
		t.Errorf("request kafka_config = %+v, want kafka_id %q", capturedConfig.KafkaConfig, csipLogAnalysisKafkaDeliveryConfigTestKafkaId)
	}
	if capturedDetail == nil {
		t.Fatal("ModifyLogAnalysisKafkaDeliveryDetail request is nil")
	}
	if len(capturedDetail.DeliveryCategories) != 1 {
		t.Fatalf("request delivery_categories has %d items, want 1", len(capturedDetail.DeliveryCategories))
	}

	var got svcsip.CsipLogAnalysisKafkaDeliveryConfigResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	minted := got.Id.ValueString()
	if len(minted) != 24 {
		t.Errorf("id = %q, want a 24-character provider-minted token", minted)
	}
	if minted == csipLogAnalysisKafkaDeliveryConfigTestImportedId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
	sourceAppIds, ok := got.SourceAppIds.Elements()[0].(types.Int64)
	if !ok || sourceAppIds.ValueInt64() != 260199972 {
		t.Errorf("source_app_ids = %v, want the cloud-reported 260199972", got.SourceAppIds)
	}
}

// TestCsipLogAnalysisKafkaDeliveryConfigCreateWarnsWhenExisting verifies the
// pre-create check warns (without failing) when the configuration already exists.
func TestCsipLogAnalysisKafkaDeliveryConfigCreateWarnsWhenExisting(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)
	csipClient := patchCsipLogAnalysisKafkaDeliveryConfigSdkClient(patches, ctx.client)
	stubCsipLogAnalysisKafkaDeliveryConfigWrites(patches, csipClient, nil, nil)
	stubCsipLogAnalysisKafkaDeliveryConfigDescribe(patches, csipClient, true)

	model := csipLogAnalysisKafkaDeliveryConfigTestModel()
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

// TestCsipLogAnalysisKafkaDeliveryConfigCreateApiError verifies a write failure
// surfaces as an error diagnostic.
func TestCsipLogAnalysisKafkaDeliveryConfigCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)
	csipClient := patchCsipLogAnalysisKafkaDeliveryConfigSdkClient(patches, ctx.client)
	stubCsipLogAnalysisKafkaDeliveryConfigDescribe(patches, csipClient, true)
	patches.ApplyMethodFunc(csipClient, "ModifyLogAnalysisKafkaDeliveryConfig", func(request *csipv20221121.ModifyLogAnalysisKafkaDeliveryConfigRequest) (*csipv20221121.ModifyLogAnalysisKafkaDeliveryConfigResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := csipLogAnalysisKafkaDeliveryConfigTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCsipLogAnalysisKafkaDeliveryConfigReadSuccess verifies Read needs no
// id-derived request field and fills an imported (all-null) configuration from
// the cloud.
func TestCsipLogAnalysisKafkaDeliveryConfigReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)
	csipClient := patchCsipLogAnalysisKafkaDeliveryConfigSdkClient(patches, ctx.client)
	stubCsipLogAnalysisKafkaDeliveryConfigDescribe(patches, csipClient, true)

	imported := csipLogAnalysisKafkaDeliveryConfigTestModel()
	imported.KafkaConfig = types.ObjectNull(svcsip.CsipLogAnalysisKafkaDeliveryConfigKafkaConfigAttrTypes())
	imported.DeliveryCategories = types.ListNull(types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisKafkaDeliveryConfigDeliveryCategoryAttrTypes()})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisKafkaDeliveryConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipLogAnalysisKafkaDeliveryConfigTestImportedId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), csipLogAnalysisKafkaDeliveryConfigTestImportedId)
	}
	kafkaId, ok := got.KafkaConfig.Attributes()["kafka_id"].(types.String)
	if !ok || kafkaId.ValueString() != csipLogAnalysisKafkaDeliveryConfigTestKafkaId {
		t.Errorf("kafka_id = %v, want the cloud value %q", kafkaId, csipLogAnalysisKafkaDeliveryConfigTestKafkaId)
	}
	if len(got.DeliveryCategories.Elements()) != 1 {
		t.Errorf("delivery_categories has %d items, want the cloud-reported 1", len(got.DeliveryCategories.Elements()))
	}
}

// TestCsipLogAnalysisKafkaDeliveryConfigReadRecordsDrift verifies Read records
// the cloud value when it differs from the state.
func TestCsipLogAnalysisKafkaDeliveryConfigReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)
	csipClient := patchCsipLogAnalysisKafkaDeliveryConfigSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaDelivery", func(request *csipv20221121.DescribeLogAnalysisKafkaDeliveryRequest) (*csipv20221121.DescribeLogAnalysisKafkaDeliveryResponse, error) {
		return &csipv20221121.DescribeLogAnalysisKafkaDeliveryResponse{Response: &csipv20221121.DescribeLogAnalysisKafkaDeliveryResponseParams{
			KafkaConfig: &csipv20221121.KafkaConfigDetailV2{
				KafkaId: csipLogAnalysisKafkaDeliveryConfigStr("ckafka-drifted"),
			},
			DeliveryCategories: csipLogAnalysisKafkaDeliveryConfigTestCategories(),
			RequestId:          csipLogAnalysisKafkaDeliveryConfigStr("fake-request-id"),
		}}, nil
	})

	model := csipLogAnalysisKafkaDeliveryConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisKafkaDeliveryConfigResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	kafkaId, ok := got.KafkaConfig.Attributes()["kafka_id"].(types.String)
	if !ok || kafkaId.ValueString() != "ckafka-drifted" {
		t.Errorf("kafka_id = %v, want the drifted cloud value ckafka-drifted", kafkaId)
	}
}

// TestCsipLogAnalysisKafkaDeliveryConfigReadNotFound verifies a describe answer
// without a configuration object (fwHelper.ErrNotFound) drops the resource from
// state.
func TestCsipLogAnalysisKafkaDeliveryConfigReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)
	csipClient := patchCsipLogAnalysisKafkaDeliveryConfigSdkClient(patches, ctx.client)
	stubCsipLogAnalysisKafkaDeliveryConfigDescribe(patches, csipClient, false)

	model := csipLogAnalysisKafkaDeliveryConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCsipLogAnalysisKafkaDeliveryConfigReadApiError verifies a describe failure
// surfaces as an error diagnostic and keeps the state.
func TestCsipLogAnalysisKafkaDeliveryConfigReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)
	csipClient := patchCsipLogAnalysisKafkaDeliveryConfigSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaDelivery", func(request *csipv20221121.DescribeLogAnalysisKafkaDeliveryRequest) (*csipv20221121.DescribeLogAnalysisKafkaDeliveryResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	model := csipLogAnalysisKafkaDeliveryConfigTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCsipLogAnalysisKafkaDeliveryConfigUpdateSuccess verifies Update keeps the
// (imported) id of the existing state and writes the changed configuration.
func TestCsipLogAnalysisKafkaDeliveryConfigUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)
	csipClient := patchCsipLogAnalysisKafkaDeliveryConfigSdkClient(patches, ctx.client)

	var (
		capturedConfig *csipv20221121.ModifyLogAnalysisKafkaDeliveryConfigRequest
		capturedDetail *csipv20221121.ModifyLogAnalysisKafkaDeliveryDetailRequest
	)
	stubCsipLogAnalysisKafkaDeliveryConfigWrites(patches, csipClient, &capturedConfig, &capturedDetail)
	stubCsipLogAnalysisKafkaDeliveryConfigDescribe(patches, csipClient, true)

	state := csipLogAnalysisKafkaDeliveryConfigTestModel()
	planned := csipLogAnalysisKafkaDeliveryConfigTestModel()
	planned.KafkaConfig = types.ObjectValueMust(svcsip.CsipLogAnalysisKafkaDeliveryConfigKafkaConfigAttrTypes(), map[string]attr.Value{
		"kafka_name":      types.StringValue(csipLogAnalysisKafkaDeliveryConfigTestKafkaName),
		"kafka_id":        types.StringValue("ckafka-updated"),
		"access_method":   types.Int64Value(2),
		"kafka_addr":      types.StringValue("21.204.240.3:9608"),
		"user_name":       types.StringNull(),
		"has_pwd":         types.Int64Value(1),
		"password":        types.StringNull(),
		"enable_ssl":      types.Int64Value(1),
		"ckafka_uin":      types.StringNull(),
		"region":          types.StringValue("ap-guangzhou"),
		"band_width":      types.Int64Null(),
		"disk_size":       types.Int64Null(),
		"kafka_version":   types.StringNull(),
		"vpc_id":          types.StringNull(),
		"subnet_id":       types.StringNull(),
		"instance_status": types.Int64Null(),
		"password_type":   types.Int64Value(0),
	})
	planned.DeliveryCategories = types.ListValueMust(
		types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisKafkaDeliveryConfigDeliveryCategoryAttrTypes()},
		[]attr.Value{
			types.ObjectValueMust(svcsip.CsipLogAnalysisKafkaDeliveryConfigDeliveryCategoryAttrTypes(), map[string]attr.Value{
				"product":         types.StringValue(csipLogAnalysisKafkaDeliveryConfigTestProduct),
				"log_category":    types.StringValue(csipLogAnalysisKafkaDeliveryConfigTestCategory),
				"switch":          types.Int64Value(0),
				"delivery_status": types.Int64Null(),
				"rule_groups": types.ListValueMust(
					types.ObjectType{AttrTypes: svcsip.CsipLogAnalysisKafkaDeliveryConfigRuleGroupAttrTypes()},
					[]attr.Value{
						types.ObjectValueMust(svcsip.CsipLogAnalysisKafkaDeliveryConfigRuleGroupAttrTypes(), map[string]attr.Value{
							"log_sub_category":    types.ListValueMust(types.StringType, []attr.Value{types.StringValue("nat_acl")}),
							"is_all_sub_category": types.Int64Value(0),
							"region":              types.StringValue("ap-guangzhou"),
							"logset_id":           types.StringNull(),
							"logset_name":         types.StringNull(),
							"topic_id":            types.StringValue(csipLogAnalysisKafkaDeliveryConfigTestTopicId),
							"topic_name":          types.StringValue("gulu_Cloud_Firewall"),
							"instance_id":         types.StringNull(),
							"delivery_status":     types.Int64Null(),
							"error_info":          types.StringNull(),
							"update_time":         types.StringNull(),
						}),
					},
				),
			}),
		},
	)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, state)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, state),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if capturedConfig == nil || capturedDetail == nil {
		t.Fatal("both write requests must be sent when the planned configuration changed")
	}

	var got svcsip.CsipLogAnalysisKafkaDeliveryConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != csipLogAnalysisKafkaDeliveryConfigTestImportedId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), csipLogAnalysisKafkaDeliveryConfigTestImportedId)
	}
}

// TestCsipLogAnalysisKafkaDeliveryConfigUpdateKeepsPlannedValues verifies the
// apply path keeps every known planned value verbatim even when the read-back
// reports a different one.
func TestCsipLogAnalysisKafkaDeliveryConfigUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)
	csipClient := patchCsipLogAnalysisKafkaDeliveryConfigSdkClient(patches, ctx.client)
	stubCsipLogAnalysisKafkaDeliveryConfigWrites(patches, csipClient, nil, nil)
	patches.ApplyMethodFunc(csipClient, "DescribeLogAnalysisKafkaDelivery", func(request *csipv20221121.DescribeLogAnalysisKafkaDeliveryRequest) (*csipv20221121.DescribeLogAnalysisKafkaDeliveryResponse, error) {
		return &csipv20221121.DescribeLogAnalysisKafkaDeliveryResponse{Response: &csipv20221121.DescribeLogAnalysisKafkaDeliveryResponseParams{
			KafkaConfig: &csipv20221121.KafkaConfigDetailV2{
				KafkaId: csipLogAnalysisKafkaDeliveryConfigStr("ckafka-normalized"),
			},
			DeliveryCategories: csipLogAnalysisKafkaDeliveryConfigTestCategories(),
			RequestId:          csipLogAnalysisKafkaDeliveryConfigStr("fake-request-id"),
		}}, nil
	})

	state := csipLogAnalysisKafkaDeliveryConfigTestModel()
	planned := csipLogAnalysisKafkaDeliveryConfigTestModel()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, state)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, state),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcsip.CsipLogAnalysisKafkaDeliveryConfigResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	kafkaId, ok := got.KafkaConfig.Attributes()["kafka_id"].(types.String)
	if !ok || kafkaId.ValueString() != csipLogAnalysisKafkaDeliveryConfigTestKafkaId {
		t.Errorf("kafka_id = %v, want the planned value %q (never the diverging cloud value)", kafkaId, csipLogAnalysisKafkaDeliveryConfigTestKafkaId)
	}
	status, ok := got.KafkaConfig.Attributes()["instance_status"].(types.Int64)
	if !ok || !status.IsNull() {
		t.Errorf("instance_status = %v, want it to stay null (planned null, never the cloud value)", status)
	}
}

// TestCsipLogAnalysisKafkaDeliveryConfigDeleteIsNoop verifies Delete calls no
// API: the account-level configuration is not reset by destroying the resource.
func TestCsipLogAnalysisKafkaDeliveryConfigDeleteIsNoop(t *testing.T) {
	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, csipLogAnalysisKafkaDeliveryConfigTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// importCsipLogAnalysisKafkaDeliveryConfig drives ImportState with the given id
// and returns whether it failed plus the id written into state.
func importCsipLogAnalysisKafkaDeliveryConfig(t *testing.T, ctx *csipLogAnalysisKafkaDeliveryConfigTestContext, id string) (bool, string) {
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

	var got svcsip.CsipLogAnalysisKafkaDeliveryConfigResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCsipLogAnalysisKafkaDeliveryConfigImportAcceptsAnyNonEmptyId verifies the
// id of a form-B configuration carries no cloud meaning: any non-empty string is
// taken as-is.
func TestCsipLogAnalysisKafkaDeliveryConfigImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)

	for _, id := range []string{csipLogAnalysisKafkaDeliveryConfigTestImportedId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := importCsipLogAnalysisKafkaDeliveryConfig(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCsipLogAnalysisKafkaDeliveryConfigImportRejectsEmptyId verifies an empty
// or whitespace-only import id is rejected instead of landing in state.
func TestCsipLogAnalysisKafkaDeliveryConfigImportRejectsEmptyId(t *testing.T) {
	ctx := newCsipLogAnalysisKafkaDeliveryConfigTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCsipLogAnalysisKafkaDeliveryConfig(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
