package antiddos_test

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
	antiddosv20250903 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/antiddos/v20250903"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svantiddos "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/antiddos"
)

const (
	antiddosResourceProtectionsTestProtectionId = "prot-3t4pafh3u10f"
	antiddosResourceProtectionsTestSensitivity  = "medium"
	antiddosResourceProtectionsTestCloudTcp     = "on"
	antiddosResourceProtectionsTestPlanTcp      = "off"
)

// antiddosResourceProtectionsStr returns a pointer to the given string.
func antiddosResourceProtectionsStr(v string) *string { return &v }

// antiddosResourceProtectionsUint64 returns a pointer to the given uint64.
func antiddosResourceProtectionsUint64(v uint64) *uint64 { return &v }

// antiddosResourceProtectionsTestCloudPolicy builds the policy the cloud
// reports. It deliberately differs from the configured policy (sensitivity
// level and TCP protocol blocking) so the assertions below can tell the
// planned value and the cloud value apart.
func antiddosResourceProtectionsTestCloudPolicy() *antiddosv20250903.ProtectionPolicy {
	return &antiddosv20250903.ProtectionPolicy{
		DefaultProtection: &antiddosv20250903.DefaultProtectionConfig{
			SensitivityLevel: antiddosResourceProtectionsStr(antiddosResourceProtectionsTestSensitivity),
		},
		GeoBlocking: &antiddosv20250903.GeoBlockingConfig{
			GeoCode: []*string{antiddosResourceProtectionsStr("AF")},
		},
		ProtocolBlocking: &antiddosv20250903.ProtocolBlockingConfig{
			TCPProtocol:   antiddosResourceProtectionsStr(antiddosResourceProtectionsTestCloudTcp),
			UDPProtocol:   antiddosResourceProtectionsStr("off"),
			ICMPProtocol:  antiddosResourceProtectionsStr("off"),
			OtherProtocol: antiddosResourceProtectionsStr("off"),
		},
		ConnectionProtection: &antiddosv20250903.ConnectionProtectionConfig{
			SourceIPNewConnectionLimit:             antiddosResourceProtectionsUint64(100),
			SourceIPConcurrentConnectionLimit:      antiddosResourceProtectionsUint64(0),
			DestinationIPNewConnectionLimit:        antiddosResourceProtectionsUint64(0),
			DestinationIPConcurrentConnectionLimit: antiddosResourceProtectionsUint64(0),
			AbnormalConnectionLimit: &antiddosv20250903.AbnormalConnectionLimit{
				AbnormalConnectThreshold: antiddosResourceProtectionsUint64(0),
				AbnormalConnectCondition: &antiddosv20250903.AbnormalConnectCondition{
					SynRatioThreshold: antiddosResourceProtectionsUint64(0),
					SynCountThreshold: antiddosResourceProtectionsUint64(0),
					ConnectTimeout:    antiddosResourceProtectionsUint64(0),
					EmptyConnection:   antiddosResourceProtectionsStr("off"),
				},
			},
		},
	}
}

// antiddosResourceProtectionsTestPolicy builds the protection_policy object.
// Only default_protection is unknown (the create-time shape of a user-omitted
// Optional+Computed sub-policy) and protocol_blocking is known: the apply
// read-back must adopt the cloud value for the former and keep the planned
// value for the latter. geo_blocking stays null, so the apply read-back must
// keep it null even though the cloud reports it.
func antiddosResourceProtectionsTestPolicy(tcpProtocol string) types.Object {
	policyAttrTypes := svantiddos.AntiddosResourceProtectionsProtectionPolicyAttrTypes()

	return types.ObjectValueMust(policyAttrTypes, map[string]attr.Value{
		"default_protection": types.ObjectUnknown(svantiddos.AntiddosResourceProtectionsDefaultProtectionAttrTypes()),
		"ip_acl_rules":       types.ObjectNull(svantiddos.AntiddosResourceProtectionsIPAclRulesAttrTypes()),
		"port_acl_rules":     types.ObjectNull(svantiddos.AntiddosResourceProtectionsPortAclRulesAttrTypes()),
		"speed_limit_rules":  types.ObjectNull(svantiddos.AntiddosResourceProtectionsSpeedLimitRulesAttrTypes()),
		"packet_filter_rules": types.ObjectNull(
			svantiddos.AntiddosResourceProtectionsPacketFilterRulesAttrTypes(),
		),
		"geo_blocking": types.ObjectNull(svantiddos.AntiddosResourceProtectionsGeoBlockingAttrTypes()),
		"protocol_blocking": types.ObjectValueMust(
			svantiddos.AntiddosResourceProtectionsProtocolBlockingAttrTypes(),
			map[string]attr.Value{
				"tcp_protocol":   types.StringValue(tcpProtocol),
				"udp_protocol":   types.StringNull(),
				"icmp_protocol":  types.StringNull(),
				"other_protocol": types.StringNull(),
			},
		),
		"connection_protection": types.ObjectNull(
			svantiddos.AntiddosResourceProtectionsConnectionProtectionAttrTypes(),
		),
		"traffic_signature": types.ObjectNull(svantiddos.AntiddosResourceProtectionsTrafficSignatureAttrTypes()),
	})
}

// antiddosResourceProtectionsTestModel builds the plan/state model.
func antiddosResourceProtectionsTestModel() svantiddos.AntiddosResourceProtectionsResourceModel {
	return svantiddos.AntiddosResourceProtectionsResourceModel{
		Id:               types.StringNull(),
		ProtectionId:     types.StringValue(antiddosResourceProtectionsTestProtectionId),
		ProtectionPolicy: antiddosResourceProtectionsTestPolicy(antiddosResourceProtectionsTestPlanTcp),
	}
}

// antiddosResourceProtectionsTestModelWithTcp builds the plan/state model with
// the given protocol_blocking.tcp_protocol value.
func antiddosResourceProtectionsTestModelWithTcp(tcpProtocol string) svantiddos.AntiddosResourceProtectionsResourceModel {
	model := antiddosResourceProtectionsTestModel()
	model.ProtectionPolicy = antiddosResourceProtectionsTestPolicy(tcpProtocol)

	return model
}

// antiddosResourceProtectionsTestContext wires the resource to a configured
// client.
type antiddosResourceProtectionsTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

// newAntiddosResourceProtectionsTestContext builds the test harness: factory +
// Configure(client injection) + schema.
func newAntiddosResourceProtectionsTestContext(t *testing.T) *antiddosResourceProtectionsTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svantiddos.NewAntiddosResourceProtectionsResource()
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

	return &antiddosResourceProtectionsTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

// plan builds a tfsdk.Plan carrying the given model.
func (c *antiddosResourceProtectionsTestContext) plan(t *testing.T, m svantiddos.AntiddosResourceProtectionsResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

// state builds a tfsdk.State carrying the given model.
func (c *antiddosResourceProtectionsTestContext) state(t *testing.T, m svantiddos.AntiddosResourceProtectionsResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchAntiddosResourceProtectionsClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchAntiddosResourceProtectionsClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *antiddosv20250903.Client {
	sdkClient := &antiddosv20250903.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosV20250903Client", sdkClient)

	return sdkClient
}

// stubAntiddosResourceProtectionsDescribe stubs the singleton policy describe.
func stubAntiddosResourceProtectionsDescribe(patches *gomonkey.Patches, sdkClient *antiddosv20250903.Client, policy *antiddosv20250903.ProtectionPolicy) {
	patches.ApplyMethodFunc(sdkClient, "DescribeDDoSProtectionPolicy", func(request *antiddosv20250903.DescribeDDoSProtectionPolicyRequest) (*antiddosv20250903.DescribeDDoSProtectionPolicyResponse, error) {
		return &antiddosv20250903.DescribeDDoSProtectionPolicyResponse{
			Response: &antiddosv20250903.DescribeDDoSProtectionPolicyResponseParams{
				ProtectionPolicy: policy,
				RequestId:        antiddosResourceProtectionsStr("fake-request-id"),
			},
		}, nil
	})
}

// antiddosResourceProtectionsSubObject returns the given sub-policy of a
// protection_policy object value.
func antiddosResourceProtectionsSubObject(t *testing.T, policy types.Object, name string) types.Object {
	t.Helper()

	if policy.IsNull() || policy.IsUnknown() {
		t.Fatalf("protection_policy is null/unknown")

		return types.ObjectNull(map[string]attr.Type{})
	}

	value, ok := policy.Attributes()[name]
	if !ok {
		t.Fatalf("protection_policy has no attribute %q", name)

		return types.ObjectNull(map[string]attr.Type{})
	}

	object, ok := value.(types.Object)
	if !ok {
		t.Fatalf("protection_policy attribute %q is not an object: %T", name, value)

		return types.ObjectNull(map[string]attr.Type{})
	}

	return object
}

// TestAntiddosResourceProtectionsCreateSuccess verifies Create takes the state
// id from the locator input, sends only the configured sub-policies, adopts the
// cloud value of an omitted sub-policy and keeps the planned value of a
// configured one.
func TestAntiddosResourceProtectionsCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosResourceProtectionsTestContext(t)
	sdkClient := patchAntiddosResourceProtectionsClient(patches, ctx.client)

	var captured *antiddosv20250903.ModifyDDoSProtectionPolicyRequest
	patches.ApplyMethodFunc(sdkClient, "ModifyDDoSProtectionPolicy", func(request *antiddosv20250903.ModifyDDoSProtectionPolicyRequest) (*antiddosv20250903.ModifyDDoSProtectionPolicyResponse, error) {
		captured = request

		return &antiddosv20250903.ModifyDDoSProtectionPolicyResponse{
			Response: &antiddosv20250903.ModifyDDoSProtectionPolicyResponseParams{
				RequestId: antiddosResourceProtectionsStr("fake-request-id"),
			},
		}, nil
	})
	stubAntiddosResourceProtectionsDescribe(patches, sdkClient, antiddosResourceProtectionsTestCloudPolicy())

	model := antiddosResourceProtectionsTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyDDoSProtectionPolicy request is nil")
	}
	if captured.ProtectionId == nil || *captured.ProtectionId != antiddosResourceProtectionsTestProtectionId {
		t.Errorf("request protection_id = %v, want %q: the locator must be sent", captured.ProtectionId, antiddosResourceProtectionsTestProtectionId)
	}
	if captured.ProtectionPolicy == nil {
		t.Fatal("request protection_policy is nil")
	}
	// The unknown planned sub-policy must not be sent: the cloud keeps its value.
	if captured.ProtectionPolicy.DefaultProtection != nil {
		t.Errorf("request default_protection = %+v, want it omitted (unknown plan)", captured.ProtectionPolicy.DefaultProtection)
	}
	// The configured sub-policy must be transmitted field by field.
	if captured.ProtectionPolicy.ProtocolBlocking == nil ||
		captured.ProtectionPolicy.ProtocolBlocking.TCPProtocol == nil ||
		*captured.ProtectionPolicy.ProtocolBlocking.TCPProtocol != antiddosResourceProtectionsTestPlanTcp {
		t.Errorf("request protocol_blocking = %+v, want tcp_protocol %q", captured.ProtectionPolicy.ProtocolBlocking, antiddosResourceProtectionsTestPlanTcp)
	}
	if captured.ProtectionPolicy.GeoBlocking != nil {
		t.Errorf("request geo_blocking = %+v, want it omitted (null plan)", captured.ProtectionPolicy.GeoBlocking)
	}

	var got svantiddos.AntiddosResourceProtectionsResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != antiddosResourceProtectionsTestProtectionId {
		t.Errorf("id = %q, want the locator value %q", got.Id.ValueString(), antiddosResourceProtectionsTestProtectionId)
	}

	defaultProtection := antiddosResourceProtectionsSubObject(t, got.ProtectionPolicy, "default_protection")
	if defaultProtection.IsNull() {
		t.Fatal("default_protection is null after apply: the unknown planned value must adopt the cloud value")
	}
	if level := defaultProtection.Attributes()["sensitivity_level"].(types.String); level.ValueString() != antiddosResourceProtectionsTestSensitivity {
		t.Errorf("default_protection.sensitivity_level = %q, want the cloud value %q", level.ValueString(), antiddosResourceProtectionsTestSensitivity)
	}

	protocolBlocking := antiddosResourceProtectionsSubObject(t, got.ProtectionPolicy, "protocol_blocking")
	if tcp := protocolBlocking.Attributes()["tcp_protocol"].(types.String); tcp.ValueString() != antiddosResourceProtectionsTestPlanTcp {
		t.Errorf("protocol_blocking.tcp_protocol = %q, want the planned value %q (the cloud value must not be adopted)",
			tcp.ValueString(), antiddosResourceProtectionsTestPlanTcp)
	}

	geoBlocking := antiddosResourceProtectionsSubObject(t, got.ProtectionPolicy, "geo_blocking")
	if !geoBlocking.IsNull() {
		t.Errorf("geo_blocking = %v, want null: a null planned sub-policy must stay null", geoBlocking)
	}
}

// TestAntiddosResourceProtectionsCreateApiError verifies a write failure
// surfaces as an error diagnostic.
func TestAntiddosResourceProtectionsCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosResourceProtectionsTestContext(t)
	sdkClient := patchAntiddosResourceProtectionsClient(patches, ctx.client)
	patches.ApplyMethodFunc(sdkClient, "ModifyDDoSProtectionPolicy", func(request *antiddosv20250903.ModifyDDoSProtectionPolicyRequest) (*antiddosv20250903.ModifyDDoSProtectionPolicyResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	model := antiddosResourceProtectionsTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAntiddosResourceProtectionsReadSuccess verifies Read addresses the policy
// by the state id and records the cloud-reported values.
func TestAntiddosResourceProtectionsReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosResourceProtectionsTestContext(t)
	sdkClient := patchAntiddosResourceProtectionsClient(patches, ctx.client)

	var gotProtectionId string
	patches.ApplyMethodFunc(sdkClient, "DescribeDDoSProtectionPolicy", func(request *antiddosv20250903.DescribeDDoSProtectionPolicyRequest) (*antiddosv20250903.DescribeDDoSProtectionPolicyResponse, error) {
		if request.ProtectionId != nil {
			gotProtectionId = *request.ProtectionId
		}

		return &antiddosv20250903.DescribeDDoSProtectionPolicyResponse{
			Response: &antiddosv20250903.DescribeDDoSProtectionPolicyResponseParams{
				ProtectionPolicy: antiddosResourceProtectionsTestCloudPolicy(),
				RequestId:        antiddosResourceProtectionsStr("fake-request-id"),
			},
		}, nil
	})

	model := antiddosResourceProtectionsTestModel()
	model.Id = types.StringValue(antiddosResourceProtectionsTestProtectionId)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotProtectionId != antiddosResourceProtectionsTestProtectionId {
		t.Errorf("DescribeDDoSProtectionPolicy called with %q, want %q", gotProtectionId, antiddosResourceProtectionsTestProtectionId)
	}

	var got svantiddos.AntiddosResourceProtectionsResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	defaultProtection := antiddosResourceProtectionsSubObject(t, got.ProtectionPolicy, "default_protection")
	if level := defaultProtection.Attributes()["sensitivity_level"].(types.String); level.ValueString() != antiddosResourceProtectionsTestSensitivity {
		t.Errorf("default_protection.sensitivity_level = %q, want the cloud value %q", level.ValueString(), antiddosResourceProtectionsTestSensitivity)
	}

	protocolBlocking := antiddosResourceProtectionsSubObject(t, got.ProtectionPolicy, "protocol_blocking")
	if tcp := protocolBlocking.Attributes()["tcp_protocol"].(types.String); tcp.ValueString() != antiddosResourceProtectionsTestCloudTcp {
		t.Errorf("protocol_blocking.tcp_protocol = %q, want the cloud value %q", tcp.ValueString(), antiddosResourceProtectionsTestCloudTcp)
	}

	geoBlocking := antiddosResourceProtectionsSubObject(t, got.ProtectionPolicy, "geo_blocking")
	if geoBlocking.IsNull() {
		t.Fatal("geo_blocking is null after refresh: Read must record the cloud value")
	}
}

// TestAntiddosResourceProtectionsReadNotFound verifies that a describe answer
// without the policy object drops the resource from state.
func TestAntiddosResourceProtectionsReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosResourceProtectionsTestContext(t)
	sdkClient := patchAntiddosResourceProtectionsClient(patches, ctx.client)
	stubAntiddosResourceProtectionsDescribe(patches, sdkClient, nil)

	model := antiddosResourceProtectionsTestModel()
	model.Id = types.StringValue(antiddosResourceProtectionsTestProtectionId)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the protection policy is confirmed gone")
	}
}

// TestAntiddosResourceProtectionsReadApiError verifies a describe failure
// surfaces as an error diagnostic and keeps the state.
func TestAntiddosResourceProtectionsReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosResourceProtectionsTestContext(t)
	sdkClient := patchAntiddosResourceProtectionsClient(patches, ctx.client)
	patches.ApplyMethodFunc(sdkClient, "DescribeDDoSProtectionPolicy", func(request *antiddosv20250903.DescribeDDoSProtectionPolicyRequest) (*antiddosv20250903.DescribeDDoSProtectionPolicyResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	model := antiddosResourceProtectionsTestModel()
	model.Id = types.StringValue(antiddosResourceProtectionsTestProtectionId)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestAntiddosResourceProtectionsUpdateSuccess verifies Update shares the write
// path and keeps the id of the existing state.
func TestAntiddosResourceProtectionsUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosResourceProtectionsTestContext(t)
	sdkClient := patchAntiddosResourceProtectionsClient(patches, ctx.client)

	var captured *antiddosv20250903.ModifyDDoSProtectionPolicyRequest
	patches.ApplyMethodFunc(sdkClient, "ModifyDDoSProtectionPolicy", func(request *antiddosv20250903.ModifyDDoSProtectionPolicyRequest) (*antiddosv20250903.ModifyDDoSProtectionPolicyResponse, error) {
		captured = request

		return &antiddosv20250903.ModifyDDoSProtectionPolicyResponse{
			Response: &antiddosv20250903.ModifyDDoSProtectionPolicyResponseParams{
				RequestId: antiddosResourceProtectionsStr("fake-request-id"),
			},
		}, nil
	})
	stubAntiddosResourceProtectionsDescribe(patches, sdkClient, antiddosResourceProtectionsTestCloudPolicy())

	stateModel := antiddosResourceProtectionsTestModel()
	stateModel.Id = types.StringValue(antiddosResourceProtectionsTestProtectionId)
	planModel := antiddosResourceProtectionsTestModelWithTcp(antiddosResourceProtectionsTestCloudTcp)
	planModel.Id = types.StringValue(antiddosResourceProtectionsTestProtectionId)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyDDoSProtectionPolicy request is nil")
	}
	if captured.ProtectionPolicy == nil || captured.ProtectionPolicy.ProtocolBlocking == nil ||
		captured.ProtectionPolicy.ProtocolBlocking.TCPProtocol == nil ||
		*captured.ProtectionPolicy.ProtocolBlocking.TCPProtocol != antiddosResourceProtectionsTestCloudTcp {
		t.Fatalf("request protection_policy = %+v, want the planned protocol_blocking tcp_protocol %q",
			captured.ProtectionPolicy, antiddosResourceProtectionsTestCloudTcp)
	}

	var got svantiddos.AntiddosResourceProtectionsResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != antiddosResourceProtectionsTestProtectionId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), antiddosResourceProtectionsTestProtectionId)
	}
}

// TestAntiddosResourceProtectionsDeleteIsNoop verifies Delete calls no API: the
// protection policy lives and dies with its protection instance.
func TestAntiddosResourceProtectionsDeleteIsNoop(t *testing.T) {
	ctx := newAntiddosResourceProtectionsTestContext(t)

	model := antiddosResourceProtectionsTestModel()
	model.Id = types.StringValue(antiddosResourceProtectionsTestProtectionId)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}
