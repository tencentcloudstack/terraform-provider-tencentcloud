package cetcd_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcetcd "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cetcd"
)

const (
	cetcdCredentialTestInstanceId = "etcd-abcd1234"
	cetcdCredentialTestCACert     = "-----BEGIN CERTIFICATE-----\nFAKE-CA\n-----END CERTIFICATE-----\n"
	cetcdCredentialTestCert       = "-----BEGIN CERTIFICATE-----\nFAKE-CERT\n-----END CERTIFICATE-----\n"
	cetcdCredentialTestKey        = "-----BEGIN PRIVATE KEY-----\nFAKE-KEY\n-----END PRIVATE KEY-----\n"
)

func cetcdCredentialStr(v string) *string { return &v }

// cetcdCredentialEntityType mirrors the credentials element object.
func cetcdCredentialEntityType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"ca_cert": tftypes.String,
		"cert":    tftypes.String,
		"key":     tftypes.String,
	}}
}

// cetcdCredentialConfigType mirrors EVERY attribute of the schema.
func cetcdCredentialConfigType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"instance_id": tftypes.String,
		"credentials": tftypes.List{ElementType: cetcdCredentialEntityType()},
	}}
}

// buildCetcdCredentialConfig builds the raw config: a nil instanceId leaves
// the lookup attribute unset; the computed output is always unset in a config.
func buildCetcdCredentialConfig(instanceId *string) tftypes.Value {
	var id interface{}
	if instanceId != nil {
		id = *instanceId
	}

	return tftypes.NewValue(cetcdCredentialConfigType(), map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, id),
		"credentials": tftypes.NewValue(tftypes.List{ElementType: cetcdCredentialEntityType()}, nil),
	})
}

// patchCetcdCredentialSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCetcdCredentialSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cetcdv20220325.Client {
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)

	return cetcdClient
}

// cetcdCredentialTestContext wires the ephemeral resource to a configured
// client.
type cetcdCredentialTestContext struct {
	resource ephemeral.EphemeralResource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCetcdCredentialTestContext(t *testing.T) *cetcdCredentialTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcetcd.NewCetcdCredentialEphemeralResource()
	configured, ok := res.(ephemeral.EphemeralResourceWithConfigure)
	if !ok {
		t.Fatalf("ephemeral resource does not implement ephemeral.EphemeralResourceWithConfigure")
	}

	var configureResp ephemeral.ConfigureResponse
	configured.Configure(
		context.Background(),
		ephemeral.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: client}},
		&configureResp,
	)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("failed to configure ephemeral resource: %v", configureResp.Diagnostics.Errors())
	}

	var schemaResp ephemeral.SchemaResponse
	res.Schema(context.Background(), ephemeral.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("failed to build schema: %v", schemaResp.Diagnostics.Errors())
	}

	return &cetcdCredentialTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

// open runs Open against the given raw config. The result starts as a COPY
// of the raw config, exactly like the framework seeds it.
func (c *cetcdCredentialTestContext) open(raw tftypes.Value) *ephemeral.OpenResponse {
	resp := &ephemeral.OpenResponse{
		Result: tfsdk.EphemeralResultData{
			Schema: c.schema,
			Raw:    raw.Copy(),
		},
	}
	c.resource.Open(context.Background(), ephemeral.OpenRequest{Config: tfsdk.Config{Schema: c.schema, Raw: raw}}, resp)

	return resp
}

// TestCetcdCredentialMetadataAndSchema verifies the type name and schema
// shape: Required lookup key, Sensitive Computed credential list, no id.
func TestCetcdCredentialMetadataAndSchema(t *testing.T) {
	ctx := newCetcdCredentialTestContext(t)

	var metaResp ephemeral.MetadataResponse
	ctx.resource.Metadata(context.Background(), ephemeral.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "tencentcloud_cetcd_credential" {
		t.Errorf("type name = %q, want tencentcloud_cetcd_credential", metaResp.TypeName)
	}

	instanceId, ok := ctx.schema.Attributes["instance_id"].(schema.StringAttribute)
	if !ok || !instanceId.Required {
		t.Errorf("instance_id must be a Required string attribute")
	}

	credentials, ok := ctx.schema.Attributes["credentials"].(schema.ListNestedAttribute)
	if !ok || !credentials.Computed || !credentials.Sensitive {
		t.Fatalf("credentials must be a Computed + Sensitive list nested attribute")
	}

	for _, key := range []string{"ca_cert", "cert", "key"} {
		attr, ok := credentials.NestedObject.Attributes[key].(schema.StringAttribute)
		if !ok {
			t.Errorf("credentials.%s must be a string attribute", key)
			continue
		}
		if !attr.Computed || !attr.Sensitive {
			t.Errorf("credentials.%s must be Computed + Sensitive", key)
		}
	}

	if _, ok := ctx.schema.Attributes["id"]; ok {
		t.Error("an ephemeral resource has no state: the schema must not declare an id attribute")
	}
}

// TestCetcdCredentialOpenSuccess verifies the lookup key reaches the API
// request and the credentials land in the result.
func TestCetcdCredentialOpenSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdCredentialTestContext(t)
	cetcdClient := patchCetcdCredentialSdkClient(patches, ctx.client)

	var captured *cetcdv20220325.DescribeEtcdCredentialsRequest
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdCredentials", func(request *cetcdv20220325.DescribeEtcdCredentialsRequest) (*cetcdv20220325.DescribeEtcdCredentialsResponse, error) {
		captured = request

		return &cetcdv20220325.DescribeEtcdCredentialsResponse{Response: &cetcdv20220325.DescribeEtcdCredentialsResponseParams{
			Credentials: []*cetcdv20220325.EtcdCredential{
				{
					CACert: cetcdCredentialStr(cetcdCredentialTestCACert),
					Cert:   cetcdCredentialStr(cetcdCredentialTestCert),
					Key:    cetcdCredentialStr(cetcdCredentialTestKey),
				},
			},
			RequestId: cetcdCredentialStr("fake-request-id"),
		}}, nil
	})

	resp := ctx.open(buildCetcdCredentialConfig(cetcdCredentialStr(cetcdCredentialTestInstanceId)))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Open failed: %v", resp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DescribeEtcdCredentials request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != cetcdCredentialTestInstanceId {
		t.Errorf("request instance_id = %v, want %q", captured.InstanceId, cetcdCredentialTestInstanceId)
	}

	var got svcetcd.CetcdCredentialEphemeralResourceModel
	if diags := resp.Result.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the result: %v", diags.Errors())
	}
	if got.InstanceId.ValueString() != cetcdCredentialTestInstanceId {
		t.Errorf("instance_id = %q, want %q", got.InstanceId.ValueString(), cetcdCredentialTestInstanceId)
	}

	var items []svcetcd.CetcdCredentialEntityModel
	if diags := got.Credentials.ElementsAs(context.Background(), &items, false); diags.HasError() {
		t.Fatalf("failed to read back the credentials list: %v", diags.Errors())
	}
	if len(items) != 1 {
		t.Fatalf("credentials length = %d, want 1", len(items))
	}
	if items[0].CACert.ValueString() != cetcdCredentialTestCACert {
		t.Errorf("credentials.ca_cert = %q, want %q", items[0].CACert.ValueString(), cetcdCredentialTestCACert)
	}
	if items[0].Cert.ValueString() != cetcdCredentialTestCert {
		t.Errorf("credentials.cert = %q, want %q", items[0].Cert.ValueString(), cetcdCredentialTestCert)
	}
	if items[0].Key.ValueString() != cetcdCredentialTestKey {
		t.Errorf("credentials.key = %q, want %q", items[0].Key.ValueString(), cetcdCredentialTestKey)
	}
}

// TestCetcdCredentialOpenMissingInstanceId verifies a missing lookup key
// fails before any API is called.
func TestCetcdCredentialOpenMissingInstanceId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdCredentialTestContext(t)
	cetcdClient := patchCetcdCredentialSdkClient(patches, ctx.client)

	called := false
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdCredentials", func(request *cetcdv20220325.DescribeEtcdCredentialsRequest) (*cetcdv20220325.DescribeEtcdCredentialsResponse, error) {
		called = true

		return nil, fmt.Errorf("must not be called")
	})

	resp := ctx.open(buildCetcdCredentialConfig(nil))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Open should fail without instance_id")
	}
	if called {
		t.Error("no API may be called when the lookup key is missing")
	}
}

// TestCetcdCredentialOpenApiError verifies an API failure surfaces as an
// error diagnostic (a plain fmt.Errorf is non-retryable: no waiting).
func TestCetcdCredentialOpenApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdCredentialTestContext(t)
	cetcdClient := patchCetcdCredentialSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdCredentials", func(request *cetcdv20220325.DescribeEtcdCredentialsRequest) (*cetcdv20220325.DescribeEtcdCredentialsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	resp := ctx.open(buildCetcdCredentialConfig(cetcdCredentialStr(cetcdCredentialTestInstanceId)))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Open should fail on an API error")
	}
}
