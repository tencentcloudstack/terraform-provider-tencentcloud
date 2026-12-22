package alb_test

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

	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svallb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albHealthCheckTemplateTestId              = "hct-12345678"
	albHealthCheckTemplateTestName            = "tf-example-hct"
	albHealthCheckTemplateTestRenamedName     = "tf-example-hct-renamed"
	albHealthCheckTemplateTestNormalizedName  = "tf-example-hct-normalized"
	albHealthCheckTemplateTestProtocol        = "TCP"
	albHealthCheckTemplateTestRenamedProtocol = "HTTP"
	albHealthCheckTemplateTestPort            = int64(8080)
	albHealthCheckTemplateTestInterval        = int64(10)
	albHealthCheckTemplateTestTimeout         = int64(5)
	albHealthCheckTemplateTestHealthy         = int64(3)
	albHealthCheckTemplateTestUnhealthy       = int64(3)
	albHealthCheckTemplateTestMethod          = "GET"
	albHealthCheckTemplateTestPath            = "/health"
	albHealthCheckTemplateTestHost            = "example.com"
	albHealthCheckTemplateTestCloudHost       = "cloud.example.com"
	albHealthCheckTemplateTestHttpVersion     = "HTTP1.1"
	albHealthCheckTemplateTestCode            = "http_2xx"
	albHealthCheckTemplateTestDriftedInterval = int64(30)
	albHealthCheckTemplateTestTagKey          = "createdBy"
	albHealthCheckTemplateTestTagValue        = "terraform"
	albHealthCheckTemplateTestDriftedTagValue = "drifted"
)

// albHealthCheckTemplateStr returns a pointer to the given string.
func albHealthCheckTemplateStr(v string) *string { return &v }

// albHealthCheckTemplateUint64 returns a pointer to the given uint64.
func albHealthCheckTemplateUint64(v uint64) *uint64 { return &v }

// albHealthCheckTemplateTestTagAttrTypes mirrors the tags element object
// type.
func albHealthCheckTemplateTestTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// albHealthCheckTemplateTestTags builds the tags set value.
func albHealthCheckTemplateTestTags(tagValue string) types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: albHealthCheckTemplateTestTagAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albHealthCheckTemplateTestTagAttrTypes(), map[string]attr.Value{
			"tag_key":   types.StringValue(albHealthCheckTemplateTestTagKey),
			"tag_value": types.StringValue(tagValue),
		}),
	})
}

// albHealthCheckTemplateTestCodes builds the health check codes set value.
func albHealthCheckTemplateTestCodes() types.Set {
	return types.SetValueMust(types.StringType, []attr.Value{types.StringValue(albHealthCheckTemplateTestCode)})
}

// albHealthCheckTemplateTestModel builds the terraform model used for
// plan/state. health_check_host and health_check_http_version are omitted by
// the configuration (see albHealthCheckTemplateTestUnknownComputed).
func albHealthCheckTemplateTestModel() svallb.AlbHealthCheckTemplateResourceModel {
	return svallb.AlbHealthCheckTemplateResourceModel{
		Id:                            types.StringValue(albHealthCheckTemplateTestId),
		HealthCheckTemplateName:       types.StringValue(albHealthCheckTemplateTestName),
		HealthCheckProtocol:           types.StringValue(albHealthCheckTemplateTestProtocol),
		HealthCheckPort:               types.Int64Value(albHealthCheckTemplateTestPort),
		HealthCheckInterval:           types.Int64Value(albHealthCheckTemplateTestInterval),
		HealthCheckTimeout:            types.Int64Value(albHealthCheckTemplateTestTimeout),
		HealthCheckHealthyThreshold:   types.Int64Value(albHealthCheckTemplateTestHealthy),
		HealthCheckUnhealthyThreshold: types.Int64Value(albHealthCheckTemplateTestUnhealthy),
		HealthCheckMethod:             types.StringValue(albHealthCheckTemplateTestMethod),
		HealthCheckPath:               types.StringValue(albHealthCheckTemplateTestPath),
		HealthCheckHost:               types.StringValue(albHealthCheckTemplateTestHost),
		HealthCheckHttpVersion:        types.StringValue(albHealthCheckTemplateTestHttpVersion),
		HealthCheckCodes:              albHealthCheckTemplateTestCodes(),
		Tags:                          albHealthCheckTemplateTestTags(albHealthCheckTemplateTestTagValue),
	}
}

// albHealthCheckTemplateTestUnknownComputed marks the attributes the framework
// plans as unknown (MarkComputedNilsAsUnknown) on a create/update: the
// user-omitted Optional+Computed health_check_host and
// health_check_http_version. The apply path must resolve each of them from the
// read-back; a plan built with typed NULLs would hide that merge entirely.
func albHealthCheckTemplateTestUnknownComputed(m svallb.AlbHealthCheckTemplateResourceModel) svallb.AlbHealthCheckTemplateResourceModel {
	m.HealthCheckHost = types.StringUnknown()
	m.HealthCheckHttpVersion = types.StringUnknown()

	return m
}

// albHealthCheckTemplateTestItem builds the DescribeHealthCheckTemplates
// response item. The cloud answers a host and an HTTP version for the omitted
// configuration, showing the unknown adoption of the apply read-back.
func albHealthCheckTemplateTestItem() *albv20251030.HealthCheckTemplate {
	return &albv20251030.HealthCheckTemplate{
		HealthCheckTemplateId:         albHealthCheckTemplateStr(albHealthCheckTemplateTestId),
		HealthCheckTemplateName:       albHealthCheckTemplateStr(albHealthCheckTemplateTestName),
		HealthCheckProtocol:           albHealthCheckTemplateStr(albHealthCheckTemplateTestProtocol),
		HealthCheckPort:               albHealthCheckTemplateUint64(uint64(albHealthCheckTemplateTestPort)),
		HealthCheckInterval:           albHealthCheckTemplateUint64(uint64(albHealthCheckTemplateTestInterval)),
		HealthCheckTimeout:            albHealthCheckTemplateUint64(uint64(albHealthCheckTemplateTestTimeout)),
		HealthCheckHealthyThreshold:   albHealthCheckTemplateUint64(uint64(albHealthCheckTemplateTestHealthy)),
		HealthCheckUnhealthyThreshold: albHealthCheckTemplateUint64(uint64(albHealthCheckTemplateTestUnhealthy)),
		HealthCheckMethod:             albHealthCheckTemplateStr(albHealthCheckTemplateTestMethod),
		HealthCheckPath:               albHealthCheckTemplateStr(albHealthCheckTemplateTestPath),
		HealthCheckHost:               albHealthCheckTemplateStr(albHealthCheckTemplateTestCloudHost),
		HealthCheckHttpVersion:        albHealthCheckTemplateStr(albHealthCheckTemplateTestHttpVersion),
		HealthCheckCodes:              []*string{albHealthCheckTemplateStr(albHealthCheckTemplateTestCode)},
		Tags: []*albv20251030.TagInfo{{
			TagKey:   albHealthCheckTemplateStr(albHealthCheckTemplateTestTagKey),
			TagValue: albHealthCheckTemplateStr(albHealthCheckTemplateTestTagValue),
		}},
	}
}

// albHealthCheckTemplateTestContext wires the resource to a configured
// client; the SDK client methods are stubbed per test case.
type albHealthCheckTemplateTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbHealthCheckTemplateTestContext(t *testing.T) *albHealthCheckTemplateTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svallb.NewAlbHealthCheckTemplateResource()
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

	return &albHealthCheckTemplateTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *albHealthCheckTemplateTestContext) plan(t *testing.T, m svallb.AlbHealthCheckTemplateResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albHealthCheckTemplateTestContext) state(t *testing.T, m svallb.AlbHealthCheckTemplateResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchAlbHealthCheckTemplateSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchAlbHealthCheckTemplateSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// stubAlbHealthCheckTemplateDescribe stubs DescribeHealthCheckTemplates with a
// fixed answer. An empty list simulates the confirmed "not found" answer.
func stubAlbHealthCheckTemplateDescribe(patches *gomonkey.Patches, albClient *albv20251030.Client, templates []*albv20251030.HealthCheckTemplate) {
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplatesWithContext", func(_ context.Context, req *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: templates,
			RequestId:            albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})
}

// TestAlbHealthCheckTemplateMetadata verifies the registered type name.
func TestAlbHealthCheckTemplateMetadata(t *testing.T) {
	ctx := newAlbHealthCheckTemplateTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_alb_health_check_template" {
		t.Errorf("type name = %q, want tencentcloud_alb_health_check_template", metadataResp.TypeName)
	}
}

// TestAlbHealthCheckTemplateCreateSuccess verifies that Create sends every
// configured field (and none of the omitted ones), tracks the returned id and
// resolves the planned-unknown attributes from the read-back.
func TestAlbHealthCheckTemplateCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateHealthCheckTemplateRequest
	patches.ApplyMethodFunc(albClient, "CreateHealthCheckTemplateWithContext", func(_ context.Context, req *albv20251030.CreateHealthCheckTemplateRequest) (*albv20251030.CreateHealthCheckTemplateResponse, error) {
		captured = req

		return &albv20251030.CreateHealthCheckTemplateResponse{Response: &albv20251030.CreateHealthCheckTemplateResponseParams{
			HealthCheckTemplateId: albHealthCheckTemplateStr(albHealthCheckTemplateTestId),
			RequestId:             albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})
	stubAlbHealthCheckTemplateDescribe(patches, albClient, []*albv20251030.HealthCheckTemplate{albHealthCheckTemplateTestItem()})

	model := albHealthCheckTemplateTestUnknownComputed(albHealthCheckTemplateTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateHealthCheckTemplate request is nil")
	}
	if captured.HealthCheckTemplateName == nil || *captured.HealthCheckTemplateName != albHealthCheckTemplateTestName {
		t.Errorf("create request health_check_template_name = %v, want %q", captured.HealthCheckTemplateName, albHealthCheckTemplateTestName)
	}
	if captured.HealthCheckProtocol == nil || *captured.HealthCheckProtocol != albHealthCheckTemplateTestProtocol {
		t.Errorf("create request health_check_protocol = %v, want %q", captured.HealthCheckProtocol, albHealthCheckTemplateTestProtocol)
	}
	if captured.HealthCheckPort == nil || *captured.HealthCheckPort != uint64(albHealthCheckTemplateTestPort) {
		t.Errorf("create request health_check_port = %v, want %d", captured.HealthCheckPort, albHealthCheckTemplateTestPort)
	}
	if captured.HealthCheckInterval == nil || *captured.HealthCheckInterval != uint64(albHealthCheckTemplateTestInterval) {
		t.Errorf("create request health_check_interval = %v, want %d", captured.HealthCheckInterval, albHealthCheckTemplateTestInterval)
	}
	if captured.HealthCheckTimeout == nil || *captured.HealthCheckTimeout != uint64(albHealthCheckTemplateTestTimeout) {
		t.Errorf("create request health_check_timeout = %v, want %d", captured.HealthCheckTimeout, albHealthCheckTemplateTestTimeout)
	}
	if captured.HealthCheckHealthyThreshold == nil || *captured.HealthCheckHealthyThreshold != uint64(albHealthCheckTemplateTestHealthy) {
		t.Errorf("create request health_check_healthy_threshold = %v, want %d", captured.HealthCheckHealthyThreshold, albHealthCheckTemplateTestHealthy)
	}
	if captured.HealthCheckUnhealthyThreshold == nil || *captured.HealthCheckUnhealthyThreshold != uint64(albHealthCheckTemplateTestUnhealthy) {
		t.Errorf("create request health_check_unhealthy_threshold = %v, want %d", captured.HealthCheckUnhealthyThreshold, albHealthCheckTemplateTestUnhealthy)
	}
	if captured.HealthCheckMethod == nil || *captured.HealthCheckMethod != albHealthCheckTemplateTestMethod {
		t.Errorf("create request health_check_method = %v, want %q", captured.HealthCheckMethod, albHealthCheckTemplateTestMethod)
	}
	if captured.HealthCheckPath == nil || *captured.HealthCheckPath != albHealthCheckTemplateTestPath {
		t.Errorf("create request health_check_path = %v, want %q", captured.HealthCheckPath, albHealthCheckTemplateTestPath)
	}
	if len(captured.HealthCheckCodes) != 1 || captured.HealthCheckCodes[0] == nil || *captured.HealthCheckCodes[0] != albHealthCheckTemplateTestCode {
		t.Errorf("create request health_check_codes = %v, want [%q]", captured.HealthCheckCodes, albHealthCheckTemplateTestCode)
	}
	if len(captured.Tags) != 1 || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != albHealthCheckTemplateTestTagKey {
		t.Errorf("create request tags = %v, want tag key %q", captured.Tags, albHealthCheckTemplateTestTagKey)
	}
	// The omitted Optional+Computed attributes must not be sent.
	if captured.HealthCheckHost != nil {
		t.Errorf("create request health_check_host = %v, want nil (omitted from the config)", captured.HealthCheckHost)
	}
	if captured.HealthCheckHttpVersion != nil {
		t.Errorf("create request health_check_http_version = %v, want nil (omitted from the config)", captured.HealthCheckHttpVersion)
	}

	var got svallb.AlbHealthCheckTemplateResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albHealthCheckTemplateTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), albHealthCheckTemplateTestId)
	}
	if got.HealthCheckTemplateName.ValueString() != albHealthCheckTemplateTestName {
		t.Errorf("health_check_template_name = %q, want the planned %q", got.HealthCheckTemplateName.ValueString(), albHealthCheckTemplateTestName)
	}
	if got.HealthCheckProtocol.ValueString() != albHealthCheckTemplateTestProtocol {
		t.Errorf("health_check_protocol = %q, want the planned %q", got.HealthCheckProtocol.ValueString(), albHealthCheckTemplateTestProtocol)
	}
	if got.HealthCheckPort.ValueInt64() != albHealthCheckTemplateTestPort {
		t.Errorf("health_check_port = %d, want the planned %d", got.HealthCheckPort.ValueInt64(), albHealthCheckTemplateTestPort)
	}
	// The planned-unknown attributes adopt the cloud answer.
	if got.HealthCheckHost.ValueString() != albHealthCheckTemplateTestCloudHost {
		t.Errorf("health_check_host = %q, want the read-back value %q (planned unknown)", got.HealthCheckHost.ValueString(), albHealthCheckTemplateTestCloudHost)
	}
	if got.HealthCheckHttpVersion.ValueString() != albHealthCheckTemplateTestHttpVersion {
		t.Errorf("health_check_http_version = %q, want the read-back value %q (planned unknown)", got.HealthCheckHttpVersion.ValueString(), albHealthCheckTemplateTestHttpVersion)
	}
}

// TestAlbHealthCheckTemplateCreateEmptyId verifies that Create fails loudly
// when the API returns no health check template id.
func TestAlbHealthCheckTemplateCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateHealthCheckTemplateWithContext", func(_ context.Context, req *albv20251030.CreateHealthCheckTemplateRequest) (*albv20251030.CreateHealthCheckTemplateResponse, error) {
		return &albv20251030.CreateHealthCheckTemplateResponse{Response: &albv20251030.CreateHealthCheckTemplateResponseParams{
			RequestId: albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albHealthCheckTemplateTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty health check template id")
	}
}

// TestAlbHealthCheckTemplateCreateApiError verifies API failures surface as
// errors.
func TestAlbHealthCheckTemplateCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateHealthCheckTemplateWithContext", func(_ context.Context, req *albv20251030.CreateHealthCheckTemplateRequest) (*albv20251030.CreateHealthCheckTemplateResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albHealthCheckTemplateTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbHealthCheckTemplateReadSuccess verifies Read queries by the tracked
// id and refreshes the state from the cloud answer.
func TestAlbHealthCheckTemplateReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var gotTemplateId string
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplatesWithContext", func(_ context.Context, req *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		if len(req.HealthCheckTemplateIds) != 1 || req.HealthCheckTemplateIds[0] == nil {
			t.Errorf("expected the health check template id filter to be passed")
		} else {
			gotTemplateId = *req.HealthCheckTemplateIds[0]
		}

		return &albv20251030.DescribeHealthCheckTemplatesResponse{Response: &albv20251030.DescribeHealthCheckTemplatesResponseParams{
			HealthCheckTemplates: []*albv20251030.HealthCheckTemplate{albHealthCheckTemplateTestItem()},
			RequestId:            albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotTemplateId != albHealthCheckTemplateTestId {
		t.Errorf("DescribeHealthCheckTemplates called with %q, want %q", gotTemplateId, albHealthCheckTemplateTestId)
	}

	var got svallb.AlbHealthCheckTemplateResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albHealthCheckTemplateTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), albHealthCheckTemplateTestId)
	}
	if got.HealthCheckTemplateName.ValueString() != albHealthCheckTemplateTestName {
		t.Errorf("health_check_template_name = %q, want %q", got.HealthCheckTemplateName.ValueString(), albHealthCheckTemplateTestName)
	}
	if got.HealthCheckHost.ValueString() != albHealthCheckTemplateTestCloudHost {
		t.Errorf("health_check_host = %q, want the cloud value %q", got.HealthCheckHost.ValueString(), albHealthCheckTemplateTestCloudHost)
	}
}

// TestAlbHealthCheckTemplateReadDetectsDrift verifies a user-configurable
// attribute is refreshed from the cloud: the state holds the planned interval
// and tag value, the cloud answers different ones, and Read must record the
// cloud values so a change made outside Terraform shows up in the next plan.
func TestAlbHealthCheckTemplateReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	drifted := albHealthCheckTemplateTestItem()
	drifted.HealthCheckInterval = albHealthCheckTemplateUint64(uint64(albHealthCheckTemplateTestDriftedInterval))
	drifted.Tags = []*albv20251030.TagInfo{{
		TagKey:   albHealthCheckTemplateStr(albHealthCheckTemplateTestTagKey),
		TagValue: albHealthCheckTemplateStr(albHealthCheckTemplateTestDriftedTagValue),
	}}
	stubAlbHealthCheckTemplateDescribe(patches, albClient, []*albv20251030.HealthCheckTemplate{drifted})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svallb.AlbHealthCheckTemplateResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.HealthCheckInterval.ValueInt64() != albHealthCheckTemplateTestDriftedInterval {
		t.Errorf("health_check_interval = %d, want the cloud value %d", got.HealthCheckInterval.ValueInt64(), albHealthCheckTemplateTestDriftedInterval)
	}

	var tags []svallb.AlbHealthCheckTemplateTagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagValue.ValueString() != albHealthCheckTemplateTestDriftedTagValue {
		t.Errorf("tags = %v, want the cloud tag value %q", tags, albHealthCheckTemplateTestDriftedTagValue)
	}
}

// TestAlbHealthCheckTemplateReadNotFound verifies that a describe list without
// the tracked health check template drops the resource from state (confirmed
// not-found).
func TestAlbHealthCheckTemplateReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	stubAlbHealthCheckTemplateDescribe(patches, albClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the health check template is confirmed gone")
	}
}

// TestAlbHealthCheckTemplateReadApiError verifies a transport failure surfaces
// as an error diagnostic and keeps the resource in state (only a CONFIRMED
// not-found may remove it). A plain fmt.Errorf is non-retryable, so the
// service retry returns at once.
func TestAlbHealthCheckTemplateReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeHealthCheckTemplatesWithContext", func(_ context.Context, req *albv20251030.DescribeHealthCheckTemplatesRequest) (*albv20251030.DescribeHealthCheckTemplatesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestAlbHealthCheckTemplateUpdateSuccess verifies Update sends the PLANNED
// values to the modify request, keeps every KNOWN planned value verbatim in
// the state and resolves the UNKNOWN values from the read-back. The describe
// stub answers a template name DIFFERENT from the plan (the cloud normalized
// it): the state must keep the planned name, otherwise Terraform core would
// fail the apply with "inconsistent result after apply".
func TestAlbHealthCheckTemplateUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyHealthCheckTemplateRequest
	patches.ApplyMethodFunc(albClient, "ModifyHealthCheckTemplateWithContext", func(_ context.Context, req *albv20251030.ModifyHealthCheckTemplateRequest) (*albv20251030.ModifyHealthCheckTemplateResponse, error) {
		captured = req

		return &albv20251030.ModifyHealthCheckTemplateResponse{Response: &albv20251030.ModifyHealthCheckTemplateResponseParams{
			RequestId: albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})

	normalized := albHealthCheckTemplateTestItem()
	normalized.HealthCheckTemplateName = albHealthCheckTemplateStr(albHealthCheckTemplateTestNormalizedName)
	normalized.HealthCheckProtocol = albHealthCheckTemplateStr(albHealthCheckTemplateTestRenamedProtocol)
	normalized.HealthCheckHost = albHealthCheckTemplateStr(albHealthCheckTemplateTestCloudHost)
	stubAlbHealthCheckTemplateDescribe(patches, albClient, []*albv20251030.HealthCheckTemplate{normalized})

	plannedModel := albHealthCheckTemplateTestModel()
	plannedModel.HealthCheckTemplateName = types.StringValue(albHealthCheckTemplateTestRenamedName)
	plannedModel.HealthCheckProtocol = types.StringValue(albHealthCheckTemplateTestRenamedProtocol)
	plannedModel = albHealthCheckTemplateTestUnknownComputed(plannedModel)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albHealthCheckTemplateTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyHealthCheckTemplate request is nil")
	}
	if captured.HealthCheckTemplateId == nil || *captured.HealthCheckTemplateId != albHealthCheckTemplateTestId {
		t.Errorf("update request health check template id = %v, want %q", captured.HealthCheckTemplateId, albHealthCheckTemplateTestId)
	}
	if captured.HealthCheckTemplateName == nil || *captured.HealthCheckTemplateName != albHealthCheckTemplateTestRenamedName {
		t.Errorf("update request health_check_template_name = %v, want the planned %q", captured.HealthCheckTemplateName, albHealthCheckTemplateTestRenamedName)
	}
	if captured.HealthCheckProtocol == nil || *captured.HealthCheckProtocol != albHealthCheckTemplateTestRenamedProtocol {
		t.Errorf("update request health_check_protocol = %v, want the planned %q", captured.HealthCheckProtocol, albHealthCheckTemplateTestRenamedProtocol)
	}
	// The planned-unknown attributes must not be sent.
	if captured.HealthCheckHost != nil {
		t.Errorf("update request health_check_host = %v, want nil (omitted from the config)", captured.HealthCheckHost)
	}

	var got svallb.AlbHealthCheckTemplateResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albHealthCheckTemplateTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), albHealthCheckTemplateTestId)
	}
	if got.HealthCheckTemplateName.ValueString() != albHealthCheckTemplateTestRenamedName {
		t.Errorf("health_check_template_name = %q, want the planned value %q (never the diverging cloud value)", got.HealthCheckTemplateName.ValueString(), albHealthCheckTemplateTestRenamedName)
	}
	if got.HealthCheckProtocol.ValueString() != albHealthCheckTemplateTestRenamedProtocol {
		t.Errorf("health_check_protocol = %q, want the planned value %q (never the diverging cloud value)", got.HealthCheckProtocol.ValueString(), albHealthCheckTemplateTestRenamedProtocol)
	}
	// The planned-unknown attributes adopt the cloud answer.
	if got.HealthCheckHost.ValueString() != albHealthCheckTemplateTestCloudHost {
		t.Errorf("health_check_host = %q, want the read-back value %q (planned unknown)", got.HealthCheckHost.ValueString(), albHealthCheckTemplateTestCloudHost)
	}
	if got.HealthCheckHttpVersion.ValueString() != albHealthCheckTemplateTestHttpVersion {
		t.Errorf("health_check_http_version = %q, want the read-back value %q (planned unknown)", got.HealthCheckHttpVersion.ValueString(), albHealthCheckTemplateTestHttpVersion)
	}
}

// TestAlbHealthCheckTemplateUpdateNoChange verifies that a plan whose covered
// attributes did not change (only the config-omitted Optional+Computed ones
// are planned unknown) calls NO write API: the call would be a pointless
// no-change request. The read-back still runs and resolves the unknowns.
func TestAlbHealthCheckTemplateUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyHealthCheckTemplateWithContext", func(_ context.Context, req *albv20251030.ModifyHealthCheckTemplateRequest) (*albv20251030.ModifyHealthCheckTemplateResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	stubAlbHealthCheckTemplateDescribe(patches, albClient, []*albv20251030.HealthCheckTemplate{albHealthCheckTemplateTestItem()})

	// The plan differs from the state ONLY in the config-omitted
	// Optional+Computed attributes (planned unknown) and tags (planned verbatim
	// through UseStateForUnknown): no covered attribute changed.
	plannedModel := albHealthCheckTemplateTestUnknownComputed(albHealthCheckTemplateTestModel())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albHealthCheckTemplateTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyHealthCheckTemplate was called %d time(s) for a no-change plan", modifyCalls)
	}

	var got svallb.AlbHealthCheckTemplateResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.HealthCheckHost.ValueString() != albHealthCheckTemplateTestCloudHost {
		t.Errorf("health_check_host = %q, want the read-back value %q (planned unknown)", got.HealthCheckHost.ValueString(), albHealthCheckTemplateTestCloudHost)
	}
}

// TestAlbHealthCheckTemplateUpdateApiError verifies that a modify failure
// surfaces as an error diagnostic.
func TestAlbHealthCheckTemplateUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "ModifyHealthCheckTemplateWithContext", func(_ context.Context, req *albv20251030.ModifyHealthCheckTemplateRequest) (*albv20251030.ModifyHealthCheckTemplateResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	plannedModel := albHealthCheckTemplateTestModel()
	plannedModel.HealthCheckTemplateName = types.StringValue(albHealthCheckTemplateTestRenamedName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albHealthCheckTemplateTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albHealthCheckTemplateTestModel()),
		}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestAlbHealthCheckTemplateDeleteSuccess verifies Delete sends the delete
// request with the tracked id.
func TestAlbHealthCheckTemplateDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)

	var captured *albv20251030.DeleteHealthCheckTemplatesRequest
	patches.ApplyMethodFunc(albClient, "DeleteHealthCheckTemplatesWithContext", func(_ context.Context, req *albv20251030.DeleteHealthCheckTemplatesRequest) (*albv20251030.DeleteHealthCheckTemplatesResponse, error) {
		captured = req

		return &albv20251030.DeleteHealthCheckTemplatesResponse{Response: &albv20251030.DeleteHealthCheckTemplatesResponseParams{
			RequestId: albHealthCheckTemplateStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteHealthCheckTemplates request is nil")
	}
	if len(captured.HealthCheckTemplateIds) != 1 || captured.HealthCheckTemplateIds[0] == nil ||
		*captured.HealthCheckTemplateIds[0] != albHealthCheckTemplateTestId {
		t.Errorf("delete request health check template ids = %v, want [%q]", captured.HealthCheckTemplateIds, albHealthCheckTemplateTestId)
	}
}

// TestAlbHealthCheckTemplateDeleteApiError verifies that a delete failure
// surfaces as an error diagnostic.
func TestAlbHealthCheckTemplateDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbHealthCheckTemplateTestContext(t)
	albClient := patchAlbHealthCheckTemplateSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DeleteHealthCheckTemplatesWithContext", func(_ context.Context, req *albv20251030.DeleteHealthCheckTemplatesRequest) (*albv20251030.DeleteHealthCheckTemplatesResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albHealthCheckTemplateTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
