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
	antiddosProtectionPolicyTestProtectionId = "prot-3t4pafh3u10f"
	antiddosProtectionPolicyTestSensitivity  = "medium"
	antiddosProtectionPolicyTestCloudTcp     = "on"
	antiddosProtectionPolicyTestPlanTcp      = "off"
)

// antiddosProtectionPolicyStr returns a pointer to the given string.
func antiddosProtectionPolicyStr(v string) *string { return &v }

// antiddosProtectionPolicyUint64 returns a pointer to the given uint64.
func antiddosProtectionPolicyUint64(v uint64) *uint64 { return &v }

// antiddosProtectionPolicyTestCloudPolicy builds the policy the cloud
// reports. It deliberately differs from the configured policy (sensitivity
// level and TCP protocol blocking) so the assertions below can tell the
// planned value and the cloud value apart.
func antiddosProtectionPolicyTestCloudPolicy() *antiddosv20250903.ProtectionPolicy {
	return &antiddosv20250903.ProtectionPolicy{
		DefaultProtection: &antiddosv20250903.DefaultProtectionConfig{
			SensitivityLevel: antiddosProtectionPolicyStr(antiddosProtectionPolicyTestSensitivity),
		},
		GeoBlocking: &antiddosv20250903.GeoBlockingConfig{
			GeoCode: []*string{antiddosProtectionPolicyStr("AF")},
		},
		ProtocolBlocking: &antiddosv20250903.ProtocolBlockingConfig{
			TCPProtocol:   antiddosProtectionPolicyStr(antiddosProtectionPolicyTestCloudTcp),
			UDPProtocol:   antiddosProtectionPolicyStr("off"),
			ICMPProtocol:  antiddosProtectionPolicyStr("off"),
			OtherProtocol: antiddosProtectionPolicyStr("off"),
		},
		ConnectionProtection: &antiddosv20250903.ConnectionProtectionConfig{
			SourceIPNewConnectionLimit:             antiddosProtectionPolicyUint64(100),
			SourceIPConcurrentConnectionLimit:      antiddosProtectionPolicyUint64(0),
			DestinationIPNewConnectionLimit:        antiddosProtectionPolicyUint64(0),
			DestinationIPConcurrentConnectionLimit: antiddosProtectionPolicyUint64(0),
			AbnormalConnectionLimit: &antiddosv20250903.AbnormalConnectionLimit{
				AbnormalConnectThreshold: antiddosProtectionPolicyUint64(0),
				AbnormalConnectCondition: &antiddosv20250903.AbnormalConnectCondition{
					SynRatioThreshold: antiddosProtectionPolicyUint64(0),
					SynCountThreshold: antiddosProtectionPolicyUint64(0),
					ConnectTimeout:    antiddosProtectionPolicyUint64(0),
					EmptyConnection:   antiddosProtectionPolicyStr("off"),
				},
			},
		},
	}
}

// antiddosProtectionPolicyTestPolicy builds the protection_policy object.
// Only default_protection is unknown (the create-time shape of a user-omitted
// Optional+Computed sub-policy) and protocol_blocking is known: the apply
// read-back must adopt the cloud value for the former and keep the planned
// value for the latter. geo_blocking stays null, so the apply read-back must
// keep it null even though the cloud reports it.
func antiddosProtectionPolicyTestPolicy(tcpProtocol string) types.Object {
	policyAttrTypes := svantiddos.AntiddosProtectionPolicyProtectionPolicyAttrTypes()

	return types.ObjectValueMust(policyAttrTypes, map[string]attr.Value{
		"default_protection": types.ObjectUnknown(svantiddos.AntiddosProtectionPolicyDefaultProtectionAttrTypes()),
		"ip_acl_rules":       types.ObjectNull(svantiddos.AntiddosProtectionPolicyIPAclRulesAttrTypes()),
		"port_acl_rules":     types.ObjectNull(svantiddos.AntiddosProtectionPolicyPortAclRulesAttrTypes()),
		"speed_limit_rules":  types.ObjectNull(svantiddos.AntiddosProtectionPolicySpeedLimitRulesAttrTypes()),
		"packet_filter_rules": types.ObjectNull(
			svantiddos.AntiddosProtectionPolicyPacketFilterRulesAttrTypes(),
		),
		"geo_blocking": types.ObjectNull(svantiddos.AntiddosProtectionPolicyGeoBlockingAttrTypes()),
		"protocol_blocking": types.ObjectValueMust(
			svantiddos.AntiddosProtectionPolicyProtocolBlockingAttrTypes(),
			map[string]attr.Value{
				"tcp_protocol":   types.StringValue(tcpProtocol),
				"udp_protocol":   types.StringNull(),
				"icmp_protocol":  types.StringNull(),
				"other_protocol": types.StringNull(),
			},
		),
		"connection_protection": types.ObjectNull(
			svantiddos.AntiddosProtectionPolicyConnectionProtectionAttrTypes(),
		),
		"traffic_signature": types.ObjectNull(svantiddos.AntiddosProtectionPolicyTrafficSignatureAttrTypes()),
	})
}

// antiddosProtectionPolicyTestModel builds the plan/state model.
func antiddosProtectionPolicyTestModel() svantiddos.AntiddosProtectionPolicyResourceModel {
	return svantiddos.AntiddosProtectionPolicyResourceModel{
		Id:               types.StringNull(),
		ProtectionId:     types.StringValue(antiddosProtectionPolicyTestProtectionId),
		ProtectionPolicy: antiddosProtectionPolicyTestPolicy(antiddosProtectionPolicyTestPlanTcp),
	}
}

// antiddosProtectionPolicyTestModelWithTcp builds the plan/state model with
// the given protocol_blocking.tcp_protocol value.
func antiddosProtectionPolicyTestModelWithTcp(tcpProtocol string) svantiddos.AntiddosProtectionPolicyResourceModel {
	model := antiddosProtectionPolicyTestModel()
	model.ProtectionPolicy = antiddosProtectionPolicyTestPolicy(tcpProtocol)

	return model
}

// antiddosProtectionPolicyTestContext wires the resource to a configured
// client.
type antiddosProtectionPolicyTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

// newAntiddosProtectionPolicyTestContext builds the test harness: factory +
// Configure(client injection) + schema.
func newAntiddosProtectionPolicyTestContext(t *testing.T) *antiddosProtectionPolicyTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svantiddos.NewAntiddosProtectionPolicyResource()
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

	return &antiddosProtectionPolicyTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

// plan builds a tfsdk.Plan carrying the given model.
func (c *antiddosProtectionPolicyTestContext) plan(t *testing.T, m svantiddos.AntiddosProtectionPolicyResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

// state builds a tfsdk.State carrying the given model.
func (c *antiddosProtectionPolicyTestContext) state(t *testing.T, m svantiddos.AntiddosProtectionPolicyResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchAntiddosProtectionPolicyClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchAntiddosProtectionPolicyClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *antiddosv20250903.Client {
	sdkClient := &antiddosv20250903.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosV20250903Client", sdkClient)

	return sdkClient
}

// stubAntiddosProtectionPolicyDescribe stubs the singleton policy describe.
func stubAntiddosProtectionPolicyDescribe(patches *gomonkey.Patches, sdkClient *antiddosv20250903.Client, policy *antiddosv20250903.ProtectionPolicy) {
	patches.ApplyMethodFunc(sdkClient, "DescribeDDoSProtectionPolicy", func(request *antiddosv20250903.DescribeDDoSProtectionPolicyRequest) (*antiddosv20250903.DescribeDDoSProtectionPolicyResponse, error) {
		return &antiddosv20250903.DescribeDDoSProtectionPolicyResponse{
			Response: &antiddosv20250903.DescribeDDoSProtectionPolicyResponseParams{
				ProtectionPolicy: policy,
				RequestId:        antiddosProtectionPolicyStr("fake-request-id"),
			},
		}, nil
	})
}

// antiddosProtectionPolicySubObject returns the given sub-policy of a
// protection_policy object value.
func antiddosProtectionPolicySubObject(t *testing.T, policy types.Object, name string) types.Object {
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

// TestAntiddosProtectionPolicyCreateSuccess verifies Create takes the state
// id from the locator input, sends only the configured sub-policies, adopts the
// cloud value of an omitted sub-policy and keeps the planned value of a
// configured one.
func TestAntiddosProtectionPolicyCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionPolicyTestContext(t)
	sdkClient := patchAntiddosProtectionPolicyClient(patches, ctx.client)

	var captured *antiddosv20250903.ModifyDDoSProtectionPolicyRequest
	patches.ApplyMethodFunc(sdkClient, "ModifyDDoSProtectionPolicy", func(request *antiddosv20250903.ModifyDDoSProtectionPolicyRequest) (*antiddosv20250903.ModifyDDoSProtectionPolicyResponse, error) {
		captured = request

		return &antiddosv20250903.ModifyDDoSProtectionPolicyResponse{
			Response: &antiddosv20250903.ModifyDDoSProtectionPolicyResponseParams{
				RequestId: antiddosProtectionPolicyStr("fake-request-id"),
			},
		}, nil
	})
	stubAntiddosProtectionPolicyDescribe(patches, sdkClient, antiddosProtectionPolicyTestCloudPolicy())

	model := antiddosProtectionPolicyTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyDDoSProtectionPolicy request is nil")
	}
	if captured.ProtectionId == nil || *captured.ProtectionId != antiddosProtectionPolicyTestProtectionId {
		t.Errorf("request protection_id = %v, want %q: the locator must be sent", captured.ProtectionId, antiddosProtectionPolicyTestProtectionId)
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
		*captured.ProtectionPolicy.ProtocolBlocking.TCPProtocol != antiddosProtectionPolicyTestPlanTcp {
		t.Errorf("request protocol_blocking = %+v, want tcp_protocol %q", captured.ProtectionPolicy.ProtocolBlocking, antiddosProtectionPolicyTestPlanTcp)
	}
	if captured.ProtectionPolicy.GeoBlocking != nil {
		t.Errorf("request geo_blocking = %+v, want it omitted (null plan)", captured.ProtectionPolicy.GeoBlocking)
	}

	var got svantiddos.AntiddosProtectionPolicyResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != antiddosProtectionPolicyTestProtectionId {
		t.Errorf("id = %q, want the locator value %q", got.Id.ValueString(), antiddosProtectionPolicyTestProtectionId)
	}

	defaultProtection := antiddosProtectionPolicySubObject(t, got.ProtectionPolicy, "default_protection")
	if defaultProtection.IsNull() {
		t.Fatal("default_protection is null after apply: the unknown planned value must adopt the cloud value")
	}
	if level := defaultProtection.Attributes()["sensitivity_level"].(types.String); level.ValueString() != antiddosProtectionPolicyTestSensitivity {
		t.Errorf("default_protection.sensitivity_level = %q, want the cloud value %q", level.ValueString(), antiddosProtectionPolicyTestSensitivity)
	}

	protocolBlocking := antiddosProtectionPolicySubObject(t, got.ProtectionPolicy, "protocol_blocking")
	if tcp := protocolBlocking.Attributes()["tcp_protocol"].(types.String); tcp.ValueString() != antiddosProtectionPolicyTestPlanTcp {
		t.Errorf("protocol_blocking.tcp_protocol = %q, want the planned value %q (the cloud value must not be adopted)",
			tcp.ValueString(), antiddosProtectionPolicyTestPlanTcp)
	}

	geoBlocking := antiddosProtectionPolicySubObject(t, got.ProtectionPolicy, "geo_blocking")
	if !geoBlocking.IsNull() {
		t.Errorf("geo_blocking = %v, want null: a null planned sub-policy must stay null", geoBlocking)
	}
}

// TestAntiddosProtectionPolicyCreateApiError verifies a write failure
// surfaces as an error diagnostic.
func TestAntiddosProtectionPolicyCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionPolicyTestContext(t)
	sdkClient := patchAntiddosProtectionPolicyClient(patches, ctx.client)
	patches.ApplyMethodFunc(sdkClient, "ModifyDDoSProtectionPolicy", func(request *antiddosv20250903.ModifyDDoSProtectionPolicyRequest) (*antiddosv20250903.ModifyDDoSProtectionPolicyResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	model := antiddosProtectionPolicyTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAntiddosProtectionPolicyReadSuccess verifies Read addresses the policy
// by the state id and records the cloud-reported values.
func TestAntiddosProtectionPolicyReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionPolicyTestContext(t)
	sdkClient := patchAntiddosProtectionPolicyClient(patches, ctx.client)

	var gotProtectionId string
	patches.ApplyMethodFunc(sdkClient, "DescribeDDoSProtectionPolicy", func(request *antiddosv20250903.DescribeDDoSProtectionPolicyRequest) (*antiddosv20250903.DescribeDDoSProtectionPolicyResponse, error) {
		if request.ProtectionId != nil {
			gotProtectionId = *request.ProtectionId
		}

		return &antiddosv20250903.DescribeDDoSProtectionPolicyResponse{
			Response: &antiddosv20250903.DescribeDDoSProtectionPolicyResponseParams{
				ProtectionPolicy: antiddosProtectionPolicyTestCloudPolicy(),
				RequestId:        antiddosProtectionPolicyStr("fake-request-id"),
			},
		}, nil
	})

	model := antiddosProtectionPolicyTestModel()
	model.Id = types.StringValue(antiddosProtectionPolicyTestProtectionId)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotProtectionId != antiddosProtectionPolicyTestProtectionId {
		t.Errorf("DescribeDDoSProtectionPolicy called with %q, want %q", gotProtectionId, antiddosProtectionPolicyTestProtectionId)
	}

	var got svantiddos.AntiddosProtectionPolicyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	defaultProtection := antiddosProtectionPolicySubObject(t, got.ProtectionPolicy, "default_protection")
	if level := defaultProtection.Attributes()["sensitivity_level"].(types.String); level.ValueString() != antiddosProtectionPolicyTestSensitivity {
		t.Errorf("default_protection.sensitivity_level = %q, want the cloud value %q", level.ValueString(), antiddosProtectionPolicyTestSensitivity)
	}

	protocolBlocking := antiddosProtectionPolicySubObject(t, got.ProtectionPolicy, "protocol_blocking")
	if tcp := protocolBlocking.Attributes()["tcp_protocol"].(types.String); tcp.ValueString() != antiddosProtectionPolicyTestCloudTcp {
		t.Errorf("protocol_blocking.tcp_protocol = %q, want the cloud value %q", tcp.ValueString(), antiddosProtectionPolicyTestCloudTcp)
	}

	geoBlocking := antiddosProtectionPolicySubObject(t, got.ProtectionPolicy, "geo_blocking")
	if geoBlocking.IsNull() {
		t.Fatal("geo_blocking is null after refresh: Read must record the cloud value")
	}
}

// TestAntiddosProtectionPolicyReadNotFound verifies that a describe answer
// without the policy object drops the resource from state.
func TestAntiddosProtectionPolicyReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionPolicyTestContext(t)
	sdkClient := patchAntiddosProtectionPolicyClient(patches, ctx.client)
	stubAntiddosProtectionPolicyDescribe(patches, sdkClient, nil)

	model := antiddosProtectionPolicyTestModel()
	model.Id = types.StringValue(antiddosProtectionPolicyTestProtectionId)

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

// TestAntiddosProtectionPolicyReadApiError verifies a describe failure
// surfaces as an error diagnostic and keeps the state.
func TestAntiddosProtectionPolicyReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionPolicyTestContext(t)
	sdkClient := patchAntiddosProtectionPolicyClient(patches, ctx.client)
	patches.ApplyMethodFunc(sdkClient, "DescribeDDoSProtectionPolicy", func(request *antiddosv20250903.DescribeDDoSProtectionPolicyRequest) (*antiddosv20250903.DescribeDDoSProtectionPolicyResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	model := antiddosProtectionPolicyTestModel()
	model.Id = types.StringValue(antiddosProtectionPolicyTestProtectionId)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestAntiddosProtectionPolicyUpdateSuccess verifies Update shares the write
// path and keeps the id of the existing state.
func TestAntiddosProtectionPolicyUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionPolicyTestContext(t)
	sdkClient := patchAntiddosProtectionPolicyClient(patches, ctx.client)

	var captured *antiddosv20250903.ModifyDDoSProtectionPolicyRequest
	patches.ApplyMethodFunc(sdkClient, "ModifyDDoSProtectionPolicy", func(request *antiddosv20250903.ModifyDDoSProtectionPolicyRequest) (*antiddosv20250903.ModifyDDoSProtectionPolicyResponse, error) {
		captured = request

		return &antiddosv20250903.ModifyDDoSProtectionPolicyResponse{
			Response: &antiddosv20250903.ModifyDDoSProtectionPolicyResponseParams{
				RequestId: antiddosProtectionPolicyStr("fake-request-id"),
			},
		}, nil
	})
	stubAntiddosProtectionPolicyDescribe(patches, sdkClient, antiddosProtectionPolicyTestCloudPolicy())

	stateModel := antiddosProtectionPolicyTestModel()
	stateModel.Id = types.StringValue(antiddosProtectionPolicyTestProtectionId)
	planModel := antiddosProtectionPolicyTestModelWithTcp(antiddosProtectionPolicyTestCloudTcp)
	planModel.Id = types.StringValue(antiddosProtectionPolicyTestProtectionId)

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
		*captured.ProtectionPolicy.ProtocolBlocking.TCPProtocol != antiddosProtectionPolicyTestCloudTcp {
		t.Fatalf("request protection_policy = %+v, want the planned protocol_blocking tcp_protocol %q",
			captured.ProtectionPolicy, antiddosProtectionPolicyTestCloudTcp)
	}

	var got svantiddos.AntiddosProtectionPolicyResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != antiddosProtectionPolicyTestProtectionId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), antiddosProtectionPolicyTestProtectionId)
	}
}

// TestAntiddosProtectionPolicyDeleteIsNoop verifies Delete calls no API: the
// protection policy lives and dies with its protection instance.
func TestAntiddosProtectionPolicyDeleteIsNoop(t *testing.T) {
	ctx := newAntiddosProtectionPolicyTestContext(t)

	model := antiddosProtectionPolicyTestModel()
	model.Id = types.StringValue(antiddosProtectionPolicyTestProtectionId)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}
