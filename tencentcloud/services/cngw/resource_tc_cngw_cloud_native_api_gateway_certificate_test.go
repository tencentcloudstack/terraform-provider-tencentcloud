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

	cngwv20230418 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cngw/v20230418"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcngw "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cngw"
)

const (
	cngwNativeCertTestGatewayId      = "gateway-12345"
	cngwNativeCertTestCertificateId  = "cert-12345"
	cngwNativeCertTestId             = cngwNativeCertTestGatewayId + "#" + cngwNativeCertTestCertificateId
	cngwNativeCertTestPlatformCertId = "ssl-cert-12345"
	cngwNativeCertTestRenamedName    = "tf-example-certificate-renamed"
	cngwNativeCertTestName           = "tf-example-certificate"
	cngwNativeCertTestNormalizedName = "tf-example-certificate-normalized"
	cngwNativeCertTestDomainA        = "a.example.com"
	cngwNativeCertTestDomainB        = "b.example.com"
	cngwNativeCertTestDriftedDomain  = "drifted.example.com"
	cngwNativeCertTestKey            = "fake-private-key"
	cngwNativeCertTestCrt            = "fake-certificate-pem"
)

// cngwNativeCertTestStr returns a pointer to the given string.
func cngwNativeCertTestStr(v string) *string { return &v }

// cngwNativeCertTestItem builds the Describe response item.
func cngwNativeCertTestItem() *cngwv20230418.KongCertificate {
	return &cngwv20230418.KongCertificate{
		Cert: &cngwv20230418.KongCertificatesPreview{
			Id:          cngwNativeCertTestStr(cngwNativeCertTestCertificateId),
			CertId:      cngwNativeCertTestStr(cngwNativeCertTestPlatformCertId),
			CertSource:  cngwNativeCertTestStr("ssl"),
			BindDomains: []*string{cngwNativeCertTestStr(cngwNativeCertTestDomainA), cngwNativeCertTestStr(cngwNativeCertTestDomainB)},
			Name:        cngwNativeCertTestStr(cngwNativeCertTestName),
			CertType:    cngwNativeCertTestStr("SVR"),
			CertUsage:   cngwNativeCertTestStr("SERVER"),
			Key:         cngwNativeCertTestStr(cngwNativeCertTestKey),
			Crt:         cngwNativeCertTestStr(cngwNativeCertTestCrt),
			Status:      cngwNativeCertTestStr("active"),
		},
	}
}

// cngwNativeCertTestModel builds the terraform model used for plan/state.
func cngwNativeCertTestModel() svcngw.CngwCloudNativeApiGatewayCertificateResourceModel {
	return svcngw.CngwCloudNativeApiGatewayCertificateResourceModel{
		Id:          types.StringValue(cngwNativeCertTestId),
		GatewayId:   types.StringValue(cngwNativeCertTestGatewayId),
		CertId:      types.StringValue(cngwNativeCertTestPlatformCertId),
		BindDomains: types.SetValueMust(types.StringType, []attr.Value{types.StringValue(cngwNativeCertTestDomainA), types.StringValue(cngwNativeCertTestDomainB)}),
		Name:        types.StringValue(cngwNativeCertTestName),
		CertType:    types.StringValue("SVR"),
		CertUsage:   types.StringValue("SERVER"),
		Key:         types.StringNull(),
		Crt:         types.StringNull(),
		CertSource:  types.StringValue("ssl"),
	}
}

// cngwNativeCertTestUnknownComputed marks the attribute the framework plans as
// unknown (MarkComputedNilsAsUnknown) on create / update: the config-omitted
// Optional+Computed cert_source.
func cngwNativeCertTestUnknownComputed(m svcngw.CngwCloudNativeApiGatewayCertificateResourceModel) svcngw.CngwCloudNativeApiGatewayCertificateResourceModel {
	m.CertSource = types.StringUnknown()

	return m
}

// assertCngwNativeCertModel asserts the identity and the refreshed fields.
func assertCngwNativeCertModel(t *testing.T, m svcngw.CngwCloudNativeApiGatewayCertificateResourceModel) {
	t.Helper()

	if m.Id.ValueString() != cngwNativeCertTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), cngwNativeCertTestId)
	}
	if m.Name.ValueString() != cngwNativeCertTestName {
		t.Errorf("name = %q, want %q", m.Name.ValueString(), cngwNativeCertTestName)
	}
	if m.CertId.ValueString() != cngwNativeCertTestPlatformCertId {
		t.Errorf("cert_id = %q, want %q", m.CertId.ValueString(), cngwNativeCertTestPlatformCertId)
	}

	var domains []string
	if diags := m.BindDomains.ElementsAs(context.Background(), &domains, false); diags.HasError() {
		t.Fatalf("bind_domains: %v", diags.Errors())
	}
	if len(domains) != 2 {
		t.Errorf("bind_domains = %v, want 2 elements", domains)
	}
}

// patchCngwNativeCertSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchCngwNativeCertSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cngwv20230418.Client {
	cngwClient := &cngwv20230418.Client{}
	patches.ApplyMethodReturn(client, "UseCngwV20230418Client", cngwClient)

	return cngwClient
}

// cngwNativeCertTestContext wires the resource to a configured client.
type cngwNativeCertTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCngwNativeCertTestContext(t *testing.T) *cngwNativeCertTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcngw.NewCngwCloudNativeApiGatewayCertificateResource()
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

	return &cngwNativeCertTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cngwNativeCertTestContext) plan(t *testing.T, m svcngw.CngwCloudNativeApiGatewayCertificateResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cngwNativeCertTestContext) state(t *testing.T, m svcngw.CngwCloudNativeApiGatewayCertificateResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCngwNativeCertCreateSuccess verifies that Create sends all request
// fields, tracks the returned certificate id and refreshes the state.
func TestCngwNativeCertCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwNativeCertTestContext(t)
	cngwClient := patchCngwNativeCertSdkClient(patches, ctx.client)

	var captured *cngwv20230418.CreateCloudNativeAPIGatewayCertificateRequest
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayCertificate", func(req *cngwv20230418.CreateCloudNativeAPIGatewayCertificateRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayCertificateResponse, error) {
		captured = req

		return &cngwv20230418.CreateCloudNativeAPIGatewayCertificateResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayCertificateResponseParams{
			Result:    &cngwv20230418.CertificateInfo{Id: cngwNativeCertTestStr(cngwNativeCertTestCertificateId)},
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayCertificateDetails", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponseParams{
			Result:    cngwNativeCertTestItem(),
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwNativeCertTestUnknownComputed(cngwNativeCertTestModel())
	model.Id = types.StringNull()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateCloudNativeAPIGatewayCertificate request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwNativeCertTestGatewayId {
		t.Errorf("create request gateway_id = %v, want %q", captured.GatewayId, cngwNativeCertTestGatewayId)
	}
	if captured.CertId == nil || *captured.CertId != cngwNativeCertTestPlatformCertId {
		t.Errorf("create request cert_id = %v, want %q", captured.CertId, cngwNativeCertTestPlatformCertId)
	}
	if captured.Name == nil || *captured.Name != cngwNativeCertTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, cngwNativeCertTestName)
	}
	if captured.CertType == nil || *captured.CertType != "SVR" {
		t.Errorf("create request cert_type = %v, want SVR", captured.CertType)
	}
	if captured.CertUsage == nil || *captured.CertUsage != "SERVER" {
		t.Errorf("create request cert_usage = %v, want SERVER", captured.CertUsage)
	}
	if len(captured.BindDomains) != 2 {
		t.Errorf("create request bind_domains = %v, want 2 elements", captured.BindDomains)
	}

	var got svcngw.CngwCloudNativeApiGatewayCertificateResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertCngwNativeCertModel(t, got)
	if got.CertSource.ValueString() != "ssl" {
		t.Errorf("cert_source = %q, want the cloud value ssl (planned unknown)", got.CertSource.ValueString())
	}
}

// TestCngwNativeCertCreateAppliesCertSource verifies that a configured
// cert_source, which only the modify API accepts, is sent right after the
// creation.
func TestCngwNativeCertCreateAppliesCertSource(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwNativeCertTestContext(t)
	cngwClient := patchCngwNativeCertSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayCertificate", func(req *cngwv20230418.CreateCloudNativeAPIGatewayCertificateRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayCertificateResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewayCertificateResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayCertificateResponseParams{
			Result:    &cngwv20230418.CertificateInfo{Id: cngwNativeCertTestStr(cngwNativeCertTestCertificateId)},
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayCertificateRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayCertificate", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayCertificateRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayCertificateResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayCertificateResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayCertificateResponseParams{
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayCertificateDetails", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponseParams{
			Result:    cngwNativeCertTestItem(),
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwNativeCertTestModel()
	model.Id = types.StringNull()
	model.CertSource = types.StringValue("native")
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayCertificate request is nil")
	}
	if captured.Id == nil || *captured.Id != cngwNativeCertTestCertificateId {
		t.Errorf("modify request id = %v, want %q", captured.Id, cngwNativeCertTestCertificateId)
	}
	if captured.CertSource == nil || *captured.CertSource != "native" {
		t.Errorf("modify request cert_source = %v, want native", captured.CertSource)
	}
}

// TestCngwNativeCertCreateEmptyId verifies that Create fails loudly when the
// API returns no certificate id.
func TestCngwNativeCertCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwNativeCertTestContext(t)
	cngwClient := patchCngwNativeCertSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayCertificate", func(req *cngwv20230418.CreateCloudNativeAPIGatewayCertificateRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayCertificateResponse, error) {
		return &cngwv20230418.CreateCloudNativeAPIGatewayCertificateResponse{Response: &cngwv20230418.CreateCloudNativeAPIGatewayCertificateResponseParams{
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})

	model := cngwNativeCertTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty certificate id")
	}
}

// TestCngwNativeCertCreateApiError verifies API failures surface as errors.
func TestCngwNativeCertCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwNativeCertTestContext(t)
	cngwClient := patchCngwNativeCertSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "CreateCloudNativeAPIGatewayCertificate", func(req *cngwv20230418.CreateCloudNativeAPIGatewayCertificateRequest) (*cngwv20230418.CreateCloudNativeAPIGatewayCertificateResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := cngwNativeCertTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCngwNativeCertReadSuccess verifies Read refreshes all leaf fields.
func TestCngwNativeCertReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwNativeCertTestContext(t)
	cngwClient := patchCngwNativeCertSdkClient(patches, ctx.client)

	var gotGatewayId, gotCertificateId string
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayCertificateDetails", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse, error) {
		if req.GatewayId != nil {
			gotGatewayId = *req.GatewayId
		}
		if req.Id != nil {
			gotCertificateId = *req.Id
		}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponseParams{
			Result:    cngwNativeCertTestItem(),
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwNativeCertTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwNativeCertTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotGatewayId != cngwNativeCertTestGatewayId {
		t.Errorf("DescribeCloudNativeAPIGatewayCertificateDetails called with gateway id %q, want %q", gotGatewayId, cngwNativeCertTestGatewayId)
	}
	if gotCertificateId != cngwNativeCertTestCertificateId {
		t.Errorf("DescribeCloudNativeAPIGatewayCertificateDetails called with id %q, want %q", gotCertificateId, cngwNativeCertTestCertificateId)
	}

	var got svcngw.CngwCloudNativeApiGatewayCertificateResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertCngwNativeCertModel(t, got)
}

// TestCngwNativeCertReadDetectsDrift verifies a user-configurable collection
// is refreshed from the cloud: the state holds two domains, the cloud now
// answers a drifted one, and Read records the cloud value.
func TestCngwNativeCertReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwNativeCertTestContext(t)
	cngwClient := patchCngwNativeCertSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayCertificateDetails", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse, error) {
		drifted := cngwNativeCertTestItem()
		drifted.Cert.BindDomains = []*string{cngwNativeCertTestStr(cngwNativeCertTestDriftedDomain)}

		return &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponseParams{
			Result:    drifted,
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwNativeCertTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwNativeCertTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcngw.CngwCloudNativeApiGatewayCertificateResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var domains []string
	if diags := got.BindDomains.ElementsAs(context.Background(), &domains, false); diags.HasError() {
		t.Fatalf("bind_domains: %v", diags.Errors())
	}
	if len(domains) != 1 || domains[0] != cngwNativeCertTestDriftedDomain {
		t.Errorf("bind_domains = %v, want the cloud value [%q]", domains, cngwNativeCertTestDriftedDomain)
	}
}

// TestCngwNativeCertReadNotFound verifies that an exact lookup without a
// result drops the resource from state (confirmed not-found).
func TestCngwNativeCertReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwNativeCertTestContext(t)
	cngwClient := patchCngwNativeCertSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayCertificateDetails", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponseParams{
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwNativeCertTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwNativeCertTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the certificate is confirmed gone")
	}
}

// TestCngwNativeCertReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
func TestCngwNativeCertReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwNativeCertTestContext(t)
	cngwClient := patchCngwNativeCertSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayCertificateDetails", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cngwNativeCertTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cngwNativeCertTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCngwNativeCertUpdateSuccess verifies Update sends the PLANNED value to
// the modify request, keeps every KNOWN planned value verbatim and resolves the
// UNKNOWN Computed value from the read-back.
func TestCngwNativeCertUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwNativeCertTestContext(t)
	cngwClient := patchCngwNativeCertSdkClient(patches, ctx.client)

	var captured *cngwv20230418.ModifyCloudNativeAPIGatewayCertificateRequest
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayCertificate", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayCertificateRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayCertificateResponse, error) {
		captured = req

		return &cngwv20230418.ModifyCloudNativeAPIGatewayCertificateResponse{Response: &cngwv20230418.ModifyCloudNativeAPIGatewayCertificateResponseParams{
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayCertificateDetails", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse, error) {
		normalized := cngwNativeCertTestItem()
		normalized.Cert.Name = cngwNativeCertTestStr(cngwNativeCertTestNormalizedName)

		return &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponseParams{
			Result:    normalized,
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwNativeCertTestModel()
	plannedModel.Name = types.StringValue(cngwNativeCertTestRenamedName)
	plannedModel.CertSource = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwNativeCertTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwNativeCertTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyCloudNativeAPIGatewayCertificate request is nil")
	}
	if captured.Id == nil || *captured.Id != cngwNativeCertTestCertificateId {
		t.Errorf("update request id = %v, want %q", captured.Id, cngwNativeCertTestCertificateId)
	}
	if captured.Name == nil || *captured.Name != cngwNativeCertTestRenamedName {
		t.Errorf("update request name = %v, want the planned %q", captured.Name, cngwNativeCertTestRenamedName)
	}

	var got svcngw.CngwCloudNativeApiGatewayCertificateResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cngwNativeCertTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), cngwNativeCertTestId)
	}
	if got.Name.ValueString() != cngwNativeCertTestRenamedName {
		t.Errorf("name = %q, want the planned value %q (never the diverging cloud value)", got.Name.ValueString(), cngwNativeCertTestRenamedName)
	}
	if got.CertSource.ValueString() != "ssl" {
		t.Errorf("cert_source = %q, want the read-back value ssl (planned unknown)", got.CertSource.ValueString())
	}
}

// TestCngwNativeCertUpdateNoChange verifies a plan whose only difference is an
// UNKNOWN config-omitted cert_source calls NO write API: the read-back still
// runs and the unknown value is resolved.
func TestCngwNativeCertUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwNativeCertTestContext(t)
	cngwClient := patchCngwNativeCertSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(cngwClient, "ModifyCloudNativeAPIGatewayCertificate", func(req *cngwv20230418.ModifyCloudNativeAPIGatewayCertificateRequest) (*cngwv20230418.ModifyCloudNativeAPIGatewayCertificateResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(cngwClient, "DescribeCloudNativeAPIGatewayCertificateDetails", func(req *cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsRequest) (*cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse, error) {
		return &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponse{Response: &cngwv20230418.DescribeCloudNativeAPIGatewayCertificateDetailsResponseParams{
			Result:    cngwNativeCertTestItem(),
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cngwNativeCertTestModel()
	plannedModel.CertSource = types.StringUnknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cngwNativeCertTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cngwNativeCertTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyCloudNativeAPIGatewayCertificate was called %d time(s) for a no-change plan", modifyCalls)
	}
}

// TestCngwNativeCertDeleteSuccess verifies Delete sends the delete request with
// the tracked ids.
func TestCngwNativeCertDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCngwNativeCertTestContext(t)
	cngwClient := patchCngwNativeCertSdkClient(patches, ctx.client)

	var captured *cngwv20230418.DeleteCloudNativeAPIGatewayCertificateRequest
	patches.ApplyMethodFunc(cngwClient, "DeleteCloudNativeAPIGatewayCertificate", func(req *cngwv20230418.DeleteCloudNativeAPIGatewayCertificateRequest) (*cngwv20230418.DeleteCloudNativeAPIGatewayCertificateResponse, error) {
		captured = req

		return &cngwv20230418.DeleteCloudNativeAPIGatewayCertificateResponse{Response: &cngwv20230418.DeleteCloudNativeAPIGatewayCertificateResponseParams{
			RequestId: cngwNativeCertTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cngwNativeCertTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteCloudNativeAPIGatewayCertificate request is nil")
	}
	if captured.GatewayId == nil || *captured.GatewayId != cngwNativeCertTestGatewayId {
		t.Errorf("delete request gateway_id = %v, want %q", captured.GatewayId, cngwNativeCertTestGatewayId)
	}
	if captured.Id == nil || *captured.Id != cngwNativeCertTestCertificateId {
		t.Errorf("delete request id = %v, want %q", captured.Id, cngwNativeCertTestCertificateId)
	}
}
