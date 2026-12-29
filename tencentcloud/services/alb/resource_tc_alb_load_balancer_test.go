package alb_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svallb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albLoadBalancerTestId            = "alb-12345678"
	albLoadBalancerTestName          = "tf-example-alb"
	albLoadBalancerTestRenamedName   = "tf-example-alb-renamed"
	albLoadBalancerTestNormalized    = "tf-example-alb-normalized"
	albLoadBalancerTestAddressType   = "Internet"
	albLoadBalancerTestVpcId         = "vpc-12345678"
	albLoadBalancerTestZoneId        = "ap-guangzhou-3"
	albLoadBalancerTestSubnetId      = "subnet-12345678"
	albLoadBalancerTestChargeType    = "POSTPAID_BY_HOUR"
	albLoadBalancerTestTagKey        = "createdBy"
	albLoadBalancerTestTagValue      = "terraform"
	albLoadBalancerTestSecurityGroup = "sg-12345678"
	albLoadBalancerTestDriftedSgId   = "sg-87654321"
	albLoadBalancerTestOperatorUin   = "100000000001"
	albLoadBalancerTestStatus        = "Active"
)

// albLoadBalancerStr returns a pointer to the given string.
func albLoadBalancerStr(v string) *string { return &v }

// albLoadBalancerBool returns a pointer to the given bool.
func albLoadBalancerBool(v bool) *bool { return &v }

// albLoadBalancerTestZoneMappingAttrTypes mirrors the zone_mappings element
// object type.
func albLoadBalancerTestZoneMappingAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"subnet_id": types.StringType,
		"zone_id":   types.StringType,
	}
}

// albLoadBalancerTestTagAttrTypes mirrors the tags element object type.
func albLoadBalancerTestTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// albLoadBalancerTestBillingConfigAttrTypes mirrors the
// load_balancer_billing_config object type.
func albLoadBalancerTestBillingConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"charge_type":          types.StringType,
		"bandwidth_package_id": types.StringType,
	}
}

// albLoadBalancerTestDeletionProtectionAttrTypes mirrors the
// deletion_protection object type.
func albLoadBalancerTestDeletionProtectionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"deletion_protection_enabled": types.BoolType,
		"reason":                      types.StringType,
	}
}

// albLoadBalancerTestModificationProtectionAttrTypes mirrors the
// modification_protection object type.
func albLoadBalancerTestModificationProtectionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"modification_protection_enabled": types.BoolType,
		"operator_uin":                    types.StringType,
		"reason":                          types.StringType,
	}
}

// albLoadBalancerTestTimeoutsAttrTypes mirrors the timeouts block attributes
// declared by the resource schema.
func albLoadBalancerTestTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
}

// albLoadBalancerTestZoneMappings builds the zone_mappings set value.
func albLoadBalancerTestZoneMappings() types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: albLoadBalancerTestZoneMappingAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albLoadBalancerTestZoneMappingAttrTypes(), map[string]attr.Value{
			"subnet_id": types.StringValue(albLoadBalancerTestSubnetId),
			"zone_id":   types.StringValue(albLoadBalancerTestZoneId),
		}),
	})
}

// albLoadBalancerTestTags builds the tags set value.
func albLoadBalancerTestTags() types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: albLoadBalancerTestTagAttrTypes()}, []attr.Value{
		types.ObjectValueMust(albLoadBalancerTestTagAttrTypes(), map[string]attr.Value{
			"tag_key":   types.StringValue(albLoadBalancerTestTagKey),
			"tag_value": types.StringValue(albLoadBalancerTestTagValue),
		}),
	})
}

// albLoadBalancerTestBillingConfig builds the billing config object value.
func albLoadBalancerTestBillingConfig() types.Object {
	return types.ObjectValueMust(albLoadBalancerTestBillingConfigAttrTypes(), map[string]attr.Value{
		"charge_type":          types.StringValue(albLoadBalancerTestChargeType),
		"bandwidth_package_id": types.StringNull(),
	})
}

// albLoadBalancerTestDeletionProtection builds the deletion protection object.
func albLoadBalancerTestDeletionProtection() types.Object {
	return types.ObjectValueMust(albLoadBalancerTestDeletionProtectionAttrTypes(), map[string]attr.Value{
		"deletion_protection_enabled": types.BoolValue(false),
		"reason":                      types.StringNull(),
	})
}

// albLoadBalancerTestModificationProtection builds the modification
// protection object.
func albLoadBalancerTestModificationProtection() types.Object {
	return types.ObjectValueMust(albLoadBalancerTestModificationProtectionAttrTypes(), map[string]attr.Value{
		"modification_protection_enabled": types.BoolValue(false),
		"operator_uin":                    types.StringNull(),
		"reason":                          types.StringNull(),
	})
}

// albLoadBalancerTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an explicit typed null value, because the raw
// zero value breaks tfsdk Plan/State reflection.
func albLoadBalancerTestModel() svallb.AlbLoadBalancerResourceModel {
	return svallb.AlbLoadBalancerResourceModel{
		Id:                        types.StringValue(albLoadBalancerTestId),
		AddressType:               types.StringValue(albLoadBalancerTestAddressType),
		LoadBalancerBillingConfig: albLoadBalancerTestBillingConfig(),
		VpcId:                     types.StringValue(albLoadBalancerTestVpcId),
		ZoneMappings:              albLoadBalancerTestZoneMappings(),
		AddressIpVersion:          types.StringNull(),
		DeletionProtection:        albLoadBalancerTestDeletionProtection(),
		InternetAddressType:       types.StringNull(),
		LoadBalancerName:          types.StringValue(albLoadBalancerTestName),
		Tags:                      albLoadBalancerTestTags(),
		ModificationProtection:    albLoadBalancerTestModificationProtection(),
		SecurityGroupIds:          types.ListValueMust(types.StringType, []attr.Value{types.StringValue(albLoadBalancerTestSecurityGroup)}),
		Timeouts: resourcetimeouts.Value{Object: types.ObjectValueMust(
			albLoadBalancerTestTimeoutsAttrTypes(),
			map[string]attr.Value{
				"create": types.StringValue("5s"),
				"update": types.StringValue("5s"),
				"delete": types.StringValue("5s"),
			},
		)},
	}
}

// albLoadBalancerTestDetail builds the DescribeLoadBalancerDetail answer.
func albLoadBalancerTestDetail() *albv20251030.LoadBalancerDetail {
	return &albv20251030.LoadBalancerDetail{
		LoadBalancerId:     albLoadBalancerStr(albLoadBalancerTestId),
		AddressType:        albLoadBalancerStr(albLoadBalancerTestAddressType),
		AddressIpVersion:   albLoadBalancerStr("IPv4"),
		LoadBalancerName:   albLoadBalancerStr(albLoadBalancerTestName),
		LoadBalancerStatus: albLoadBalancerStr(albLoadBalancerTestStatus),
		VpcId:              albLoadBalancerStr(albLoadBalancerTestVpcId),
		DeletionProtection: &albv20251030.DeletionProtectionConfig{
			DeletionProtectionEnabled: albLoadBalancerBool(false),
		},
		ModificationProtection: &albv20251030.ModificationProtectionInfo{
			ModificationProtectionEnabled: albLoadBalancerBool(false),
			OperatorUin:                   albLoadBalancerStr(albLoadBalancerTestOperatorUin),
		},
		SecurityGroupIds: []*string{albLoadBalancerStr(albLoadBalancerTestSecurityGroup)},
		Tags: []*albv20251030.TagInfo{
			{
				TagKey:   albLoadBalancerStr(albLoadBalancerTestTagKey),
				TagValue: albLoadBalancerStr(albLoadBalancerTestTagValue),
			},
		},
		LoadBalancerBillingConfig: &albv20251030.LoadBalancerBillingConfig{
			ChargeType: albLoadBalancerStr(albLoadBalancerTestChargeType),
		},
		ZoneMappings: []*albv20251030.ZoneMappingInfo{
			{
				SubnetId: albLoadBalancerStr(albLoadBalancerTestSubnetId),
				ZoneId:   albLoadBalancerStr(albLoadBalancerTestZoneId),
			},
		},
	}
}

// assertAlbLoadBalancerModel asserts the model fields refreshed from the cloud
// answer.
func assertAlbLoadBalancerModel(t *testing.T, m svallb.AlbLoadBalancerResourceModel) {
	t.Helper()

	if m.Id.ValueString() != albLoadBalancerTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), albLoadBalancerTestId)
	}
	if m.LoadBalancerName.ValueString() != albLoadBalancerTestName {
		t.Errorf("load_balancer_name = %q, want %q", m.LoadBalancerName.ValueString(), albLoadBalancerTestName)
	}

	var securityGroupIds []string
	if diags := m.SecurityGroupIds.ElementsAs(context.Background(), &securityGroupIds, false); diags.HasError() {
		t.Fatalf("security_group_ids: %v", diags.Errors())
	}
	if len(securityGroupIds) != 1 || securityGroupIds[0] != albLoadBalancerTestSecurityGroup {
		t.Errorf("security_group_ids = %v, want [%q]", securityGroupIds, albLoadBalancerTestSecurityGroup)
	}
}

// albLoadBalancerTestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
type albLoadBalancerTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbLoadBalancerTestContext(t *testing.T) *albLoadBalancerTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svallb.NewAlbLoadBalancerResource()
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

	return &albLoadBalancerTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *albLoadBalancerTestContext) plan(t *testing.T, m svallb.AlbLoadBalancerResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albLoadBalancerTestContext) state(t *testing.T, m svallb.AlbLoadBalancerResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// config builds a tfsdk.Config from the model; the model then carries the
// configuration values while the plan/state carry the framework-proposed ones.
func (c *albLoadBalancerTestContext) config(t *testing.T, m svallb.AlbLoadBalancerResourceModel) tfsdk.Config {
	t.Helper()

	plan := c.plan(t, m)
	return tfsdk.Config{Schema: c.schema, Raw: plan.Raw}
}

// albLoadBalancerTestBillingConfigWith builds the billing config object with an
// explicit bandwidth package id value.
func albLoadBalancerTestBillingConfigWith(bandwidthPackageId types.String) types.Object {
	return types.ObjectValueMust(albLoadBalancerTestBillingConfigAttrTypes(), map[string]attr.Value{
		"charge_type":          types.StringValue(albLoadBalancerTestChargeType),
		"bandwidth_package_id": bandwidthPackageId,
	})
}

// patchAlbLoadBalancerSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchAlbLoadBalancerSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// stubAlbLoadBalancerDetail stubs DescribeLoadBalancerDetail with a fixed
// answer. A nil detail simulates the confirmed "not found" answer.
func stubAlbLoadBalancerDetail(patches *gomonkey.Patches, albClient *albv20251030.Client, detail *albv20251030.LoadBalancerDetail) {
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return &albv20251030.DescribeLoadBalancerDetailResponse{Response: &albv20251030.DescribeLoadBalancerDetailResponseParams{
			LoadBalancerDetail: detail,
			RequestId:          albLoadBalancerStr("fake-request-id"),
		}}, nil
	})
}

// TestAlbLoadBalancerMetadata verifies the registered type name.
func TestAlbLoadBalancerMetadata(t *testing.T) {
	ctx := newAlbLoadBalancerTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_alb_load_balancer" {
		t.Errorf("type name = %q, want tencentcloud_alb_load_balancer", metadataResp.TypeName)
	}
}

// TestAlbLoadBalancerCreateSuccess verifies that Create sends the request
// fields, waits for the async create, applies the post-create APIs and
// refreshes the state.
func TestAlbLoadBalancerCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateLoadBalancerRequest
	patches.ApplyMethodFunc(albClient, "CreateLoadBalancerWithContext", func(_ context.Context, req *albv20251030.CreateLoadBalancerRequest) (*albv20251030.CreateLoadBalancerResponse, error) {
		captured = req

		return &albv20251030.CreateLoadBalancerResponse{Response: &albv20251030.CreateLoadBalancerResponseParams{
			LoadBalancerId: albLoadBalancerStr(albLoadBalancerTestId),
			RequestId:      albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	var capturedSecurityGroups *albv20251030.SetLoadBalancerSecurityGroupsRequest
	patches.ApplyMethodFunc(albClient, "SetLoadBalancerSecurityGroupsWithContext", func(_ context.Context, req *albv20251030.SetLoadBalancerSecurityGroupsRequest) (*albv20251030.SetLoadBalancerSecurityGroupsResponse, error) {
		capturedSecurityGroups = req

		return &albv20251030.SetLoadBalancerSecurityGroupsResponse{Response: &albv20251030.SetLoadBalancerSecurityGroupsResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	var capturedProtection *albv20251030.ModifyLoadBalancerModificationProtectionRequest
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerModificationProtectionWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerModificationProtectionRequest) (*albv20251030.ModifyLoadBalancerModificationProtectionResponse, error) {
		capturedProtection = req

		return &albv20251030.ModifyLoadBalancerModificationProtectionResponse{Response: &albv20251030.ModifyLoadBalancerModificationProtectionResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	stubAlbLoadBalancerDetail(patches, albClient, albLoadBalancerTestDetail())

	model := albLoadBalancerTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateLoadBalancer request is nil")
	}
	if captured.AddressType == nil || *captured.AddressType != albLoadBalancerTestAddressType {
		t.Errorf("create request address_type = %v, want %q", captured.AddressType, albLoadBalancerTestAddressType)
	}
	if captured.VpcId == nil || *captured.VpcId != albLoadBalancerTestVpcId {
		t.Errorf("create request vpc_id = %v, want %q", captured.VpcId, albLoadBalancerTestVpcId)
	}
	if captured.LoadBalancerBillingConfig == nil || captured.LoadBalancerBillingConfig.ChargeType == nil ||
		*captured.LoadBalancerBillingConfig.ChargeType != albLoadBalancerTestChargeType {
		t.Errorf("create request charge_type = %v, want %q", captured.LoadBalancerBillingConfig, albLoadBalancerTestChargeType)
	}
	if len(captured.ZoneMappings) != 1 || captured.ZoneMappings[0].SubnetId == nil ||
		*captured.ZoneMappings[0].SubnetId != albLoadBalancerTestSubnetId {
		t.Errorf("create request zone_mappings = %v, want subnet %q", captured.ZoneMappings, albLoadBalancerTestSubnetId)
	}
	if len(captured.Tags) != 1 || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != albLoadBalancerTestTagKey {
		t.Errorf("create request tags = %v, want tag key %q", captured.Tags, albLoadBalancerTestTagKey)
	}
	if captured.ClientToken == nil || *captured.ClientToken == "" {
		t.Error("create request client_token should be generated internally")
	}

	if capturedSecurityGroups == nil {
		t.Fatal("SetLoadBalancerSecurityGroups request is nil")
	}
	if capturedSecurityGroups.LoadBalancerId == nil || *capturedSecurityGroups.LoadBalancerId != albLoadBalancerTestId {
		t.Errorf("security groups request load_balancer_id = %v, want %q", capturedSecurityGroups.LoadBalancerId, albLoadBalancerTestId)
	}
	if len(capturedSecurityGroups.SecurityGroups) != 1 || capturedSecurityGroups.SecurityGroups[0] == nil ||
		*capturedSecurityGroups.SecurityGroups[0] != albLoadBalancerTestSecurityGroup {
		t.Errorf("security groups request = %v, want [%q]", capturedSecurityGroups.SecurityGroups, albLoadBalancerTestSecurityGroup)
	}

	if capturedProtection == nil {
		t.Fatal("ModifyLoadBalancerModificationProtection request is nil")
	}
	if capturedProtection.ModificationProtectionEnabled == nil || *capturedProtection.ModificationProtectionEnabled {
		t.Errorf("modification protection request enabled = %v, want false", capturedProtection.ModificationProtectionEnabled)
	}

	var got svallb.AlbLoadBalancerResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbLoadBalancerModel(t, got)
}

// TestAlbLoadBalancerCreateEmptyId verifies that Create fails loudly when the
// API returns no load balancer id.
func TestAlbLoadBalancerCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateLoadBalancerWithContext", func(_ context.Context, req *albv20251030.CreateLoadBalancerRequest) (*albv20251030.CreateLoadBalancerResponse, error) {
		return &albv20251030.CreateLoadBalancerResponse{Response: &albv20251030.CreateLoadBalancerResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	model := albLoadBalancerTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty load balancer id")
	}
}

// TestAlbLoadBalancerCreateApiError verifies that API failures surface as
// error diagnostics.
func TestAlbLoadBalancerCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateLoadBalancerWithContext", func(_ context.Context, req *albv20251030.CreateLoadBalancerRequest) (*albv20251030.CreateLoadBalancerResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	model := albLoadBalancerTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbLoadBalancerCreateWaitTimeout verifies that an instance that never
// becomes active ends the apply with an error once the short user timeout
// elapses, which exercises the `timeouts` block end to end.
func TestAlbLoadBalancerCreateWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateLoadBalancerWithContext", func(_ context.Context, req *albv20251030.CreateLoadBalancerRequest) (*albv20251030.CreateLoadBalancerResponse, error) {
		return &albv20251030.CreateLoadBalancerResponse{Response: &albv20251030.CreateLoadBalancerResponseParams{
			LoadBalancerId: albLoadBalancerStr(albLoadBalancerTestId),
			RequestId:      albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	provisioning := albLoadBalancerTestDetail()
	provisioning.LoadBalancerStatus = albLoadBalancerStr("Provisioning")
	stubAlbLoadBalancerDetail(patches, albClient, provisioning)

	model := albLoadBalancerTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the instance never becomes active")
	}
}

// TestAlbLoadBalancerReadSuccess verifies that Read refreshes the cloud-side
// fields from DescribeLoadBalancerDetail.
func TestAlbLoadBalancerReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	var gotLoadBalancerId string
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		if req.LoadBalancerId != nil {
			gotLoadBalancerId = *req.LoadBalancerId
		}

		return &albv20251030.DescribeLoadBalancerDetailResponse{Response: &albv20251030.DescribeLoadBalancerDetailResponseParams{
			LoadBalancerDetail: albLoadBalancerTestDetail(),
			RequestId:          albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	model := albLoadBalancerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotLoadBalancerId != albLoadBalancerTestId {
		t.Errorf("DescribeLoadBalancerDetail called with %q, want %q", gotLoadBalancerId, albLoadBalancerTestId)
	}

	var got svallb.AlbLoadBalancerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbLoadBalancerModel(t, got)
}

// TestAlbLoadBalancerReadDetectsSecurityGroupDrift verifies that the cloud
// answer wins over the stored value, so a change made outside Terraform shows
// up in the next plan.
func TestAlbLoadBalancerReadDetectsSecurityGroupDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	drifted := albLoadBalancerTestDetail()
	drifted.SecurityGroupIds = []*string{albLoadBalancerStr(albLoadBalancerTestDriftedSgId)}
	stubAlbLoadBalancerDetail(patches, albClient, drifted)

	model := albLoadBalancerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svallb.AlbLoadBalancerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var securityGroupIds []string
	if diags := got.SecurityGroupIds.ElementsAs(context.Background(), &securityGroupIds, false); diags.HasError() {
		t.Fatalf("security_group_ids: %v", diags.Errors())
	}
	if len(securityGroupIds) != 1 || securityGroupIds[0] != albLoadBalancerTestDriftedSgId {
		t.Errorf("security_group_ids = %v, want the cloud value [%q]", securityGroupIds, albLoadBalancerTestDriftedSgId)
	}
}

// TestAlbLoadBalancerReadNormalizesAddressType verifies that the read-back
// address type of DescribeLoadBalancerDetail (which documents the
// `Internet/Public` form) is stored in the form the write APIs accept, so it
// does not produce a permanent address_type diff.
func TestAlbLoadBalancerReadNormalizesAddressType(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	detail := albLoadBalancerTestDetail()
	detail.AddressType = albLoadBalancerStr("Internet/Public")
	stubAlbLoadBalancerDetail(patches, albClient, detail)

	model := albLoadBalancerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svallb.AlbLoadBalancerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.AddressType.ValueString() != albLoadBalancerTestAddressType {
		t.Errorf("address_type = %q, want the normalized %q", got.AddressType.ValueString(), albLoadBalancerTestAddressType)
	}
}

// TestAlbLoadBalancerReadNotFound verifies that a confirmed absent load
// balancer is dropped from state.
func TestAlbLoadBalancerReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)
	stubAlbLoadBalancerDetail(patches, albClient, nil)

	model := albLoadBalancerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the load balancer is confirmed gone")
	}
}

// TestAlbLoadBalancerReadApiError verifies that describe failures surface as
// error diagnostics.
func TestAlbLoadBalancerReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	model := albLoadBalancerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
}

// TestAlbLoadBalancerUpdateAttributes verifies that the attributes update API
// receives the planned name, waits for the async task and records the
// post-update cloud state from the read-back (not the plan).
func TestAlbLoadBalancerUpdateAttributes(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyLoadBalancerAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerAttributesRequest) (*albv20251030.ModifyLoadBalancerAttributesResponse, error) {
		captured = req

		return &albv20251030.ModifyLoadBalancerAttributesResponse{Response: &albv20251030.ModifyLoadBalancerAttributesResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	normalized := albLoadBalancerTestDetail()
	normalized.LoadBalancerName = albLoadBalancerStr(albLoadBalancerTestNormalized)
	stubAlbLoadBalancerDetail(patches, albClient, normalized)

	plannedModel := albLoadBalancerTestModel()
	plannedModel.LoadBalancerName = types.StringValue(albLoadBalancerTestRenamedName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albLoadBalancerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albLoadBalancerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLoadBalancerAttributes request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albLoadBalancerTestId {
		t.Errorf("update request load_balancer_id = %v, want %q", captured.LoadBalancerId, albLoadBalancerTestId)
	}
	if captured.LoadBalancerName == nil || *captured.LoadBalancerName != albLoadBalancerTestRenamedName {
		t.Errorf("update request load_balancer_name = %v, want the planned %q", captured.LoadBalancerName, albLoadBalancerTestRenamedName)
	}

	// The apply read-back keeps the planned value verbatim: the state must
	// equal the plan even though the cloud reported a normalized name. The
	// normalized value is surfaced by the next Read refresh instead.
	var got svallb.AlbLoadBalancerResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.LoadBalancerName.ValueString() != albLoadBalancerTestRenamedName {
		t.Errorf("load_balancer_name = %q, want the planned %q", got.LoadBalancerName.ValueString(), albLoadBalancerTestRenamedName)
	}
}

// TestAlbLoadBalancerUpdateTimeoutsOnly verifies that a plan differing from
// the state in the `timeouts` block alone calls no write API.
func TestAlbLoadBalancerUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	attributesCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerAttributesRequest) (*albv20251030.ModifyLoadBalancerAttributesResponse, error) {
		attributesCalls++

		return nil, fmt.Errorf("the attributes API must not be called")
	})

	addressTypeCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerAddressTypeWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerAddressTypeRequest) (*albv20251030.ModifyLoadBalancerAddressTypeResponse, error) {
		addressTypeCalls++

		return nil, fmt.Errorf("the address type API must not be called")
	})

	protectionCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerModificationProtectionWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerModificationProtectionRequest) (*albv20251030.ModifyLoadBalancerModificationProtectionResponse, error) {
		protectionCalls++

		return nil, fmt.Errorf("the modification protection API must not be called")
	})

	securityGroupCalls := 0
	patches.ApplyMethodFunc(albClient, "SetLoadBalancerSecurityGroupsWithContext", func(_ context.Context, req *albv20251030.SetLoadBalancerSecurityGroupsRequest) (*albv20251030.SetLoadBalancerSecurityGroupsResponse, error) {
		securityGroupCalls++

		return nil, fmt.Errorf("the security groups API must not be called")
	})

	stubAlbLoadBalancerDetail(patches, albClient, albLoadBalancerTestDetail())

	plannedModel := albLoadBalancerTestModel()
	plannedModel.Timeouts = resourcetimeouts.Value{Object: types.ObjectValueMust(
		albLoadBalancerTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("9s"),
			"delete": types.StringValue("5s"),
		},
	)}

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albLoadBalancerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albLoadBalancerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if attributesCalls != 0 || addressTypeCalls != 0 || protectionCalls != 0 || securityGroupCalls != 0 {
		t.Errorf("write APIs were called for a timeouts-only change: attributes=%d address_type=%d protection=%d security_groups=%d",
			attributesCalls, addressTypeCalls, protectionCalls, securityGroupCalls)
	}
}

// TestAlbLoadBalancerUpdateSecurityGroups verifies that the security group API
// receives the planned values.
func TestAlbLoadBalancerUpdateSecurityGroups(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	var captured *albv20251030.SetLoadBalancerSecurityGroupsRequest
	patches.ApplyMethodFunc(albClient, "SetLoadBalancerSecurityGroupsWithContext", func(_ context.Context, req *albv20251030.SetLoadBalancerSecurityGroupsRequest) (*albv20251030.SetLoadBalancerSecurityGroupsResponse, error) {
		captured = req

		return &albv20251030.SetLoadBalancerSecurityGroupsResponse{Response: &albv20251030.SetLoadBalancerSecurityGroupsResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	drifted := albLoadBalancerTestDetail()
	drifted.SecurityGroupIds = []*string{albLoadBalancerStr(albLoadBalancerTestDriftedSgId)}
	stubAlbLoadBalancerDetail(patches, albClient, drifted)

	plannedModel := albLoadBalancerTestModel()
	plannedModel.SecurityGroupIds = types.ListValueMust(types.StringType, []attr.Value{types.StringValue(albLoadBalancerTestDriftedSgId)})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albLoadBalancerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albLoadBalancerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("SetLoadBalancerSecurityGroups request is nil")
	}
	if len(captured.SecurityGroups) != 1 || captured.SecurityGroups[0] == nil ||
		*captured.SecurityGroups[0] != albLoadBalancerTestDriftedSgId {
		t.Errorf("security groups request = %v, want [%q]", captured.SecurityGroups, albLoadBalancerTestDriftedSgId)
	}
}

// TestAlbLoadBalancerUpdateModificationProtection verifies that the
// modification protection API receives the planned values.
func TestAlbLoadBalancerUpdateModificationProtection(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyLoadBalancerModificationProtectionRequest
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerModificationProtectionWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerModificationProtectionRequest) (*albv20251030.ModifyLoadBalancerModificationProtectionResponse, error) {
		captured = req

		return &albv20251030.ModifyLoadBalancerModificationProtectionResponse{Response: &albv20251030.ModifyLoadBalancerModificationProtectionResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	stubAlbLoadBalancerDetail(patches, albClient, albLoadBalancerTestDetail())

	plannedModel := albLoadBalancerTestModel()
	plannedModel.ModificationProtection = types.ObjectValueMust(albLoadBalancerTestModificationProtectionAttrTypes(), map[string]attr.Value{
		"modification_protection_enabled": types.BoolValue(true),
		"operator_uin":                    types.StringNull(),
		"reason":                          types.StringValue("protected by terraform"),
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albLoadBalancerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albLoadBalancerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLoadBalancerModificationProtection request is nil")
	}
	if captured.ModificationProtectionEnabled == nil || !*captured.ModificationProtectionEnabled {
		t.Errorf("modification protection request enabled = %v, want true", captured.ModificationProtectionEnabled)
	}
	if captured.Reason == nil || *captured.Reason != "protected by terraform" {
		t.Errorf("modification protection request reason = %v, want the planned reason", captured.Reason)
	}
}

// TestAlbLoadBalancerUpdateAddressType verifies that the address type API
// receives the planned values.
func TestAlbLoadBalancerUpdateAddressType(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyLoadBalancerAddressTypeRequest
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerAddressTypeWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerAddressTypeRequest) (*albv20251030.ModifyLoadBalancerAddressTypeResponse, error) {
		captured = req

		return &albv20251030.ModifyLoadBalancerAddressTypeResponse{Response: &albv20251030.ModifyLoadBalancerAddressTypeResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	intranet := albLoadBalancerTestDetail()
	intranet.AddressType = albLoadBalancerStr("Intranet")
	stubAlbLoadBalancerDetail(patches, albClient, intranet)

	plannedModel := albLoadBalancerTestModel()
	plannedModel.AddressType = types.StringValue("Intranet")

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albLoadBalancerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albLoadBalancerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLoadBalancerAddressType request is nil")
	}
	if captured.AddressType == nil || *captured.AddressType != "Intranet" {
		t.Errorf("address type request = %v, want Intranet", captured.AddressType)
	}
	if len(captured.ZoneMappings) != 1 || captured.ZoneMappings[0].SubnetId == nil ||
		*captured.ZoneMappings[0].SubnetId != albLoadBalancerTestSubnetId {
		t.Errorf("address type request zone_mappings = %v, want subnet %q", captured.ZoneMappings, albLoadBalancerTestSubnetId)
	}
}

// TestAlbLoadBalancerDeleteSuccess verifies that Delete sends the delete
// request and then waits until the instance is gone.
func TestAlbLoadBalancerDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	var captured *albv20251030.DeleteLoadBalancersRequest
	patches.ApplyMethodFunc(albClient, "DeleteLoadBalancersWithContext", func(_ context.Context, req *albv20251030.DeleteLoadBalancersRequest) (*albv20251030.DeleteLoadBalancersResponse, error) {
		captured = req

		return &albv20251030.DeleteLoadBalancersResponse{Response: &albv20251030.DeleteLoadBalancersResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	// The instance-status wait polls the describe API; a missing detail object
	// is the terminal "destroyed" state and is reported on the first call.
	stubAlbLoadBalancerDetail(patches, albClient, nil)

	model := albLoadBalancerTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteLoadBalancers request is nil")
	}
	if len(captured.LoadBalancerIds) != 1 || captured.LoadBalancerIds[0] == nil ||
		*captured.LoadBalancerIds[0] != albLoadBalancerTestId {
		t.Errorf("delete request load_balancer_ids = %v, want [%q]", captured.LoadBalancerIds, albLoadBalancerTestId)
	}
}

// TestAlbLoadBalancerDeleteApiError verifies that delete API failures surface
// as error diagnostics.
func TestAlbLoadBalancerDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DeleteLoadBalancersWithContext", func(_ context.Context, req *albv20251030.DeleteLoadBalancersRequest) (*albv20251030.DeleteLoadBalancersResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	model := albLoadBalancerTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestAlbLoadBalancerCreateSkipsEmptySecurityGroups verifies that an
// explicitly empty security group set does not produce a
// SetLoadBalancerSecurityGroups call: the API requires a non-empty list and the
// created instance already has no security group bound.
func TestAlbLoadBalancerCreateSkipsEmptySecurityGroups(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(albClient, "CreateLoadBalancerWithContext", func(_ context.Context, req *albv20251030.CreateLoadBalancerRequest) (*albv20251030.CreateLoadBalancerResponse, error) {
		return &albv20251030.CreateLoadBalancerResponse{Response: &albv20251030.CreateLoadBalancerResponseParams{
			LoadBalancerId: albLoadBalancerStr(albLoadBalancerTestId),
			RequestId:      albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerModificationProtectionWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerModificationProtectionRequest) (*albv20251030.ModifyLoadBalancerModificationProtectionResponse, error) {
		return &albv20251030.ModifyLoadBalancerModificationProtectionResponse{Response: &albv20251030.ModifyLoadBalancerModificationProtectionResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	securityGroupCalls := 0
	patches.ApplyMethodFunc(albClient, "SetLoadBalancerSecurityGroupsWithContext", func(_ context.Context, req *albv20251030.SetLoadBalancerSecurityGroupsRequest) (*albv20251030.SetLoadBalancerSecurityGroupsResponse, error) {
		securityGroupCalls++

		return nil, fmt.Errorf("the security groups API must not be called for an empty set")
	})

	noSecurityGroups := albLoadBalancerTestDetail()
	noSecurityGroups.SecurityGroupIds = []*string{}
	stubAlbLoadBalancerDetail(patches, albClient, noSecurityGroups)

	model := albLoadBalancerTestModel()
	model.SecurityGroupIds = types.ListValueMust(types.StringType, []attr.Value{})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if securityGroupCalls != 0 {
		t.Errorf("SetLoadBalancerSecurityGroups was called %d time(s) for an empty security group set", securityGroupCalls)
	}
}

// TestAlbLoadBalancerUpdateRejectsEmptySecurityGroups verifies that clearing
// security_group_ids is reported as an error instead of sending a request
// without the mandatory SecurityGroups field.
func TestAlbLoadBalancerUpdateRejectsEmptySecurityGroups(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	securityGroupCalls := 0
	patches.ApplyMethodFunc(albClient, "SetLoadBalancerSecurityGroupsWithContext", func(_ context.Context, req *albv20251030.SetLoadBalancerSecurityGroupsRequest) (*albv20251030.SetLoadBalancerSecurityGroupsResponse, error) {
		securityGroupCalls++

		return &albv20251030.SetLoadBalancerSecurityGroupsResponse{Response: &albv20251030.SetLoadBalancerSecurityGroupsResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	stubAlbLoadBalancerDetail(patches, albClient, albLoadBalancerTestDetail())

	plannedModel := albLoadBalancerTestModel()
	plannedModel.SecurityGroupIds = types.ListValueMust(types.StringType, []attr.Value{})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albLoadBalancerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albLoadBalancerTestModel()),
		}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail when security_group_ids is cleared")
	}
	if securityGroupCalls != 0 {
		t.Errorf("SetLoadBalancerSecurityGroups was called %d time(s) for an empty security group set", securityGroupCalls)
	}
}

// TestAlbLoadBalancerReadTreatsResourceNotFoundAsGone verifies that the
// ResourceNotFound API error (the form the cloud actually reports a missing
// load balancer with) is translated into "not found", so Read removes the
// resource instead of failing the refresh.
func TestAlbLoadBalancerReadTreatsResourceNotFoundAsGone(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError(albv20251030.RESOURCENOTFOUND_LOADBALANCER, "the load balancer does not exist", "fake-request-id")
	})

	model := albLoadBalancerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error when the instance is confirmed gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the load balancer is confirmed gone")
	}
}

// TestAlbLoadBalancerDeleteWaitsThroughResourceNotFound verifies that the
// destroy wait treats the ResourceNotFound API error as the terminal state, so
// a deletion never spins until the timeout.
func TestAlbLoadBalancerDeleteWaitsThroughResourceNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(albClient, "DeleteLoadBalancersWithContext", func(_ context.Context, req *albv20251030.DeleteLoadBalancersRequest) (*albv20251030.DeleteLoadBalancersResponse, error) {
		return &albv20251030.DeleteLoadBalancersResponse{Response: &albv20251030.DeleteLoadBalancersResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return nil, sdkErrors.NewTencentCloudSDKError(albv20251030.RESOURCENOTFOUND, "the load balancer does not exist", "fake-request-id")
	})

	model := albLoadBalancerTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete should succeed once the instance is gone: %v", deleteResp.Diagnostics.Errors())
	}
}

// TestAlbLoadBalancerReadKeepsEmptyBandwidthPackageIdNull verifies that the
// empty BandwidthPackageId the API answers for an unset shared bandwidth
// package is normalized to null: keeping "" would differ from the null
// configuration on every plan and force an endless replacement of the
// RequiresReplace-protected object.
func TestAlbLoadBalancerReadKeepsEmptyBandwidthPackageIdNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	detail := albLoadBalancerTestDetail()
	detail.LoadBalancerBillingConfig = &albv20251030.LoadBalancerBillingConfig{
		ChargeType:         albLoadBalancerStr(albLoadBalancerTestChargeType),
		BandwidthPackageId: albLoadBalancerStr(""),
	}
	stubAlbLoadBalancerDetail(patches, albClient, detail)

	model := albLoadBalancerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svallb.AlbLoadBalancerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var billingConfig svallb.AlbLoadBalancerBillingConfigModel
	if diags := got.LoadBalancerBillingConfig.As(context.Background(), &billingConfig, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("failed to read back the billing config: %v", diags.Errors())
	}
	if !billingConfig.BandwidthPackageId.IsNull() {
		t.Errorf("bandwidth_package_id = %q, want null for an empty cloud answer", billingConfig.BandwidthPackageId.ValueString())
	}
}

// TestAlbLoadBalancerReadKeepsReasonWhenCloudAnswersEmpty verifies that an
// empty protection reason coming from the cloud is normalized to null instead
// of overwriting the configured value with "": a stored "" would differ from
// the configuration on every plan and never converge.
func TestAlbLoadBalancerReadKeepsReasonWhenCloudAnswersEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	detail := albLoadBalancerTestDetail()
	detail.DeletionProtection = &albv20251030.DeletionProtectionConfig{
		DeletionProtectionEnabled: albLoadBalancerBool(true),
		Reason:                    albLoadBalancerStr(""),
	}
	detail.ModificationProtection = &albv20251030.ModificationProtectionInfo{
		ModificationProtectionEnabled: albLoadBalancerBool(true),
		OperatorUin:                   albLoadBalancerStr(albLoadBalancerTestOperatorUin),
		Reason:                        albLoadBalancerStr(""),
	}
	stubAlbLoadBalancerDetail(patches, albClient, detail)

	model := albLoadBalancerTestModel()
	model.DeletionProtection = types.ObjectValueMust(albLoadBalancerTestDeletionProtectionAttrTypes(), map[string]attr.Value{
		"deletion_protection_enabled": types.BoolValue(true),
		"reason":                      types.StringNull(),
	})
	model.ModificationProtection = types.ObjectValueMust(albLoadBalancerTestModificationProtectionAttrTypes(), map[string]attr.Value{
		"modification_protection_enabled": types.BoolValue(true),
		"operator_uin":                    types.StringNull(),
		"reason":                          types.StringNull(),
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svallb.AlbLoadBalancerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var deletionProtection svallb.AlbLoadBalancerDeletionProtectionModel
	if diags := got.DeletionProtection.As(context.Background(), &deletionProtection, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("failed to read back deletion_protection: %v", diags.Errors())
	}
	if !deletionProtection.Reason.IsNull() {
		t.Errorf("deletion_protection.reason = %q, want null for an empty cloud answer", deletionProtection.Reason.ValueString())
	}

	var modificationProtection svallb.AlbLoadBalancerModificationProtectionModel
	if diags := got.ModificationProtection.As(context.Background(), &modificationProtection, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("failed to read back modification_protection: %v", diags.Errors())
	}
	if !modificationProtection.Reason.IsNull() {
		t.Errorf("modification_protection.reason = %q, want null for an empty cloud answer", modificationProtection.Reason.ValueString())
	}
}

// TestAlbLoadBalancerUpdateDoesNotSendEmptyReason verifies that a cleared
// protection reason is not forwarded to the cloud: both APIs document a 1~255
// character length, so an empty string would be rejected. The field is simply
// omitted, which keeps the current cloud-side reason.
func TestAlbLoadBalancerUpdateDoesNotSendEmptyReason(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	var capturedAttributes *albv20251030.ModifyLoadBalancerAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerAttributesRequest) (*albv20251030.ModifyLoadBalancerAttributesResponse, error) {
		capturedAttributes = req

		return &albv20251030.ModifyLoadBalancerAttributesResponse{Response: &albv20251030.ModifyLoadBalancerAttributesResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	var capturedProtection *albv20251030.ModifyLoadBalancerModificationProtectionRequest
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerModificationProtectionWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerModificationProtectionRequest) (*albv20251030.ModifyLoadBalancerModificationProtectionResponse, error) {
		capturedProtection = req

		return &albv20251030.ModifyLoadBalancerModificationProtectionResponse{Response: &albv20251030.ModifyLoadBalancerModificationProtectionResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	stubAlbLoadBalancerDetail(patches, albClient, albLoadBalancerTestDetail())

	plannedModel := albLoadBalancerTestModel()
	plannedModel.DeletionProtection = types.ObjectValueMust(albLoadBalancerTestDeletionProtectionAttrTypes(), map[string]attr.Value{
		"deletion_protection_enabled": types.BoolValue(true),
		"reason":                      types.StringValue(""),
	})
	plannedModel.ModificationProtection = types.ObjectValueMust(albLoadBalancerTestModificationProtectionAttrTypes(), map[string]attr.Value{
		"modification_protection_enabled": types.BoolValue(true),
		"operator_uin":                    types.StringNull(),
		"reason":                          types.StringValue(""),
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albLoadBalancerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albLoadBalancerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if capturedAttributes == nil {
		t.Fatal("ModifyLoadBalancerAttributes request is nil")
	}
	if capturedAttributes.DeletionProtection == nil {
		t.Fatal("ModifyLoadBalancerAttributes deletion_protection is nil")
	}
	if capturedAttributes.DeletionProtection.Reason != nil {
		t.Errorf("deletion_protection reason = %q, want the field omitted for an empty value", *capturedAttributes.DeletionProtection.Reason)
	}

	if capturedProtection == nil {
		t.Fatal("ModifyLoadBalancerModificationProtection request is nil")
	}
	if capturedProtection.Reason != nil {
		t.Errorf("modification_protection reason = %q, want the field omitted for an empty value", *capturedProtection.Reason)
	}
}

// TestAlbLoadBalancerRejectsEmptyReasonInConfig verifies that an explicitly
// empty protection reason is rejected at validation time: the APIs document a
// 1~255 character length and the provider omits the field when empty, so
// accepting it would silently ignore the configuration.
func TestAlbLoadBalancerRejectsEmptyReasonInConfig(t *testing.T) {
	ctx := newAlbLoadBalancerTestContext(t)

	deletionProtection, ok := ctx.schema.Attributes["deletion_protection"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatal("deletion_protection is not a SingleNestedAttribute")
	}
	modificationProtection, ok := ctx.schema.Attributes["modification_protection"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatal("modification_protection is not a SingleNestedAttribute")
	}

	reasonPath := path.Root("deletion_protection").AtName("reason")
	for name, attribute := range map[string]schema.StringAttribute{
		"deletion_protection.reason":     deletionProtection.Attributes["reason"].(schema.StringAttribute),
		"modification_protection.reason": modificationProtection.Attributes["reason"].(schema.StringAttribute),
	} {
		if len(attribute.Validators) == 0 {
			t.Fatalf("%s declares no validator", name)
		}

		response := &validator.StringResponse{}
		for _, v := range attribute.Validators {
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        reasonPath,
				ConfigValue: types.StringValue(""),
			}, response)
		}
		if !response.Diagnostics.HasError() {
			t.Errorf("%s accepted an empty value", name)
		}

		okResponse := &validator.StringResponse{}
		for _, v := range attribute.Validators {
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        reasonPath,
				ConfigValue: types.StringValue("kept for audit"),
			}, okResponse)
		}
		if okResponse.Diagnostics.HasError() {
			t.Errorf("%s rejected a valid non-empty value: %v", name, okResponse.Diagnostics.Errors())
		}
	}
}

// TestAlbLoadBalancerZoneMappingsForceReplace verifies that zone_mappings
// carries RequiresReplace: no ALB API can change the availability zones of an
// existing instance, so a change must recreate instead of being sent to
// ModifyLoadBalancerAddressType (which only switches the network type).
func TestAlbLoadBalancerZoneMappingsForceReplace(t *testing.T) {
	ctx := newAlbLoadBalancerTestContext(t)

	attribute, ok := ctx.schema.Attributes["zone_mappings"].(schema.SetNestedAttribute)
	if !ok {
		t.Fatal("zone_mappings is not a SetNestedAttribute")
	}

	if len(attribute.PlanModifiers) == 0 {
		t.Fatal("zone_mappings carries no plan modifier")
	}

	// The plan modifier interface exposes its intent through Description; a
	// RequiresReplace modifier is the only one that announces a recreation.
	requiresReplace := false
	for _, modifier := range attribute.PlanModifiers {
		if strings.Contains(modifier.Description(context.Background()), "destroy and recreate") {
			requiresReplace = true
			break
		}
	}
	if !requiresReplace {
		t.Error("zone_mappings has no RequiresReplace plan modifier")
	}
}

// TestAlbLoadBalancerAddressTypeUpdateReusesStateZoneMappings verifies that an
// address type switch forwards the CURRENT zone mappings (from state) rather
// than any (replace-only) planned difference, so the request keeps addressing
// the same subnets.
func TestAlbLoadBalancerAddressTypeUpdateReusesStateZoneMappings(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyLoadBalancerAddressTypeRequest
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerAddressTypeWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerAddressTypeRequest) (*albv20251030.ModifyLoadBalancerAddressTypeResponse, error) {
		captured = req

		return &albv20251030.ModifyLoadBalancerAddressTypeResponse{Response: &albv20251030.ModifyLoadBalancerAddressTypeResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	intranet := albLoadBalancerTestDetail()
	intranet.AddressType = albLoadBalancerStr("Intranet")
	stubAlbLoadBalancerDetail(patches, albClient, intranet)

	plannedModel := albLoadBalancerTestModel()
	plannedModel.AddressType = types.StringValue("Intranet")

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albLoadBalancerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albLoadBalancerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLoadBalancerAddressType request is nil")
	}
	if len(captured.ZoneMappings) != 1 || captured.ZoneMappings[0].SubnetId == nil ||
		*captured.ZoneMappings[0].SubnetId != albLoadBalancerTestSubnetId {
		t.Errorf("address type request zone_mappings = %v, want the state subnet %q", captured.ZoneMappings, albLoadBalancerTestSubnetId)
	}
}

// TestAlbLoadBalancerSecurityGroupIdsIsOrderedList verifies that
// security_group_ids is an ordered list: security groups are matched from top
// to bottom by priority, so a Set would lose the declared order.
func TestAlbLoadBalancerSecurityGroupIdsIsOrderedList(t *testing.T) {
	ctx := newAlbLoadBalancerTestContext(t)

	if _, ok := ctx.schema.Attributes["security_group_ids"].(schema.ListAttribute); !ok {
		t.Fatalf("security_group_ids is not a ListAttribute (got %T)", ctx.schema.Attributes["security_group_ids"])
	}

	// The order declared by the practitioner must reach the API unchanged.
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	var captured *albv20251030.SetLoadBalancerSecurityGroupsRequest
	patches.ApplyMethodFunc(albClient, "SetLoadBalancerSecurityGroupsWithContext", func(_ context.Context, req *albv20251030.SetLoadBalancerSecurityGroupsRequest) (*albv20251030.SetLoadBalancerSecurityGroupsResponse, error) {
		captured = req

		return &albv20251030.SetLoadBalancerSecurityGroupsResponse{Response: &albv20251030.SetLoadBalancerSecurityGroupsResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	second := "sg-second"
	ordered := albLoadBalancerTestDetail()
	ordered.SecurityGroupIds = []*string{albLoadBalancerStr(albLoadBalancerTestSecurityGroup), albLoadBalancerStr(second)}
	stubAlbLoadBalancerDetail(patches, albClient, ordered)

	plannedModel := albLoadBalancerTestModel()
	plannedModel.SecurityGroupIds = types.ListValueMust(types.StringType, []attr.Value{
		types.StringValue(albLoadBalancerTestSecurityGroup),
		types.StringValue(second),
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, albLoadBalancerTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, albLoadBalancerTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("SetLoadBalancerSecurityGroups request is nil")
	}
	if len(captured.SecurityGroups) != 2 ||
		captured.SecurityGroups[0] == nil || *captured.SecurityGroups[0] != albLoadBalancerTestSecurityGroup ||
		captured.SecurityGroups[1] == nil || *captured.SecurityGroups[1] != second {
		t.Errorf("security groups request = %v, want the declared order [%q %q]", captured.SecurityGroups, albLoadBalancerTestSecurityGroup, second)
	}
}

// TestAlbLoadBalancerModifyPlanKeepsCloudFilledBandwidthPackageId verifies the
// fix for the endless replacement: once a bandwidth package is attached (here
// assumed to be recorded in state by Read, e.g. through
// tencentcloud_alb_load_balancer_bandwidth_package_attachment), a
// configuration that omits load_balancer_billing_config.bandwidth_package_id
// must plan an unknown leaf back to the prior state value instead of null, so
// no diff (and no RequiresReplace) is produced.
func TestAlbLoadBalancerModifyPlanKeepsCloudFilledBandwidthPackageId(t *testing.T) {
	ctxT := newAlbLoadBalancerTestContext(t)

	state := albLoadBalancerTestModel()
	state.LoadBalancerBillingConfig = albLoadBalancerTestBillingConfigWith(types.StringValue("bwp-hfc2j9ho"))

	// Proposed plan after MarkComputedNilsAsUnknown: the config-omitted
	// Optional+Computed leaf is planned unknown.
	plan := state
	plan.LoadBalancerBillingConfig = albLoadBalancerTestBillingConfigWith(types.StringUnknown())

	config := state
	config.LoadBalancerBillingConfig = albLoadBalancerTestBillingConfigWith(types.StringNull())

	modifier, ok := ctxT.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctxT.plan(t, plan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctxT.config(t, config),
		Plan:   ctxT.plan(t, plan),
		State:  ctxT.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svallb.AlbLoadBalancerResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	if !got.LoadBalancerBillingConfig.Equal(state.LoadBalancerBillingConfig) {
		t.Errorf("load_balancer_billing_config = %v, want the prior state value %v (plan converged)", got.LoadBalancerBillingConfig, state.LoadBalancerBillingConfig)
	}
	if len(modifyResp.RequiresReplace) != 0 {
		t.Errorf("RequiresReplace = %v, want none when the configuration omits bandwidth_package_id", modifyResp.RequiresReplace)
	}
}

// TestAlbLoadBalancerModifyPlanKeepsConfiguredBandwidthPackageChange verifies a
// configured bandwidth_package_id still produces a real diff: the plan value
// wins and is not overwritten by the prior state value.
func TestAlbLoadBalancerModifyPlanKeepsConfiguredBandwidthPackageChange(t *testing.T) {
	ctxT := newAlbLoadBalancerTestContext(t)

	state := albLoadBalancerTestModel()
	state.LoadBalancerBillingConfig = albLoadBalancerTestBillingConfigWith(types.StringValue("bwp-hfc2j9ho"))

	plan := state
	plan.LoadBalancerBillingConfig = albLoadBalancerTestBillingConfigWith(types.StringValue("bwp-87654321"))

	config := state
	config.LoadBalancerBillingConfig = albLoadBalancerTestBillingConfigWith(types.StringValue("bwp-87654321"))

	modifier, ok := ctxT.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	modifyResp := &resource.ModifyPlanResponse{}
	modifyResp.Plan = ctxT.plan(t, plan)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctxT.config(t, config),
		Plan:   ctxT.plan(t, plan),
		State:  ctxT.state(t, state),
	}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svallb.AlbLoadBalancerResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back the modified plan: %v", diags.Errors())
	}
	if !got.LoadBalancerBillingConfig.Equal(plan.LoadBalancerBillingConfig) {
		t.Errorf("load_balancer_billing_config = %v, want the configured %v", got.LoadBalancerBillingConfig, plan.LoadBalancerBillingConfig)
	}
}

// TestAlbLoadBalancerModifyPlanCreateDestroyNoPanic verifies ModifyPlan stays a
// no-op on the create (null prior state) and destroy (null proposed plan)
// paths.
func TestAlbLoadBalancerModifyPlanCreateDestroyNoPanic(t *testing.T) {
	ctxT := newAlbLoadBalancerTestContext(t)

	modifier, ok := ctxT.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithModifyPlan")
	}

	model := albLoadBalancerTestModel()
	modifyPlan := ctxT.plan(t, model)

	// Destroy: null proposed plan.
	var destroyResp resource.ModifyPlanResponse
	destroyResp.Plan = modifyPlan
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctxT.config(t, model),
		State:  ctxT.state(t, model),
		Plan:   tfsdk.Plan{Schema: ctxT.schema},
	}, &destroyResp)
	if destroyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed on destroy: %v", destroyResp.Diagnostics.Errors())
	}

	// Create: null prior state.
	var createResp resource.ModifyPlanResponse
	createResp.Plan = modifyPlan
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: ctxT.config(t, model),
		State:  tfsdk.State{Schema: ctxT.schema},
		Plan:   modifyPlan,
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed on create: %v", createResp.Diagnostics.Errors())
	}
}

// TestAlbLoadBalancerBillingConfigPlanModifiers verifies the replacement
// modifiers moved from the whole object onto the individual fields:
// charge_type still forces recreation when changed, and bandwidth_package_id is
// Optional+Computed with RequiresReplaceIfConfigured so a config-omitted
// (cloud-filled) value never replaces the instance.
func TestAlbLoadBalancerBillingConfigPlanModifiers(t *testing.T) {
	ctxT := newAlbLoadBalancerTestContext(t)

	attribute, ok := ctxT.schema.Attributes["load_balancer_billing_config"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatal("load_balancer_billing_config is not a SingleNestedAttribute")
	}

	if len(attribute.PlanModifiers) != 0 {
		t.Error("load_balancer_billing_config must not carry an object-level plan modifier")
	}

	chargeType, ok := attribute.Attributes["charge_type"].(schema.StringAttribute)
	if !ok {
		t.Fatal("charge_type is not a StringAttribute")
	}
	if !hasRequiresReplaceModifier(chargeType.PlanModifiers) {
		t.Error("charge_type has no RequiresReplace plan modifier")
	}

	bandwidthPackageId, ok := attribute.Attributes["bandwidth_package_id"].(schema.StringAttribute)
	if !ok {
		t.Fatal("bandwidth_package_id is not a StringAttribute")
	}
	if !bandwidthPackageId.Optional || !bandwidthPackageId.Computed {
		t.Errorf("bandwidth_package_id Optional=%v Computed=%v, want both true", bandwidthPackageId.Optional, bandwidthPackageId.Computed)
	}
	if !hasRequiresReplaceModifier(bandwidthPackageId.PlanModifiers) {
		t.Error("bandwidth_package_id has no RequiresReplace plan modifier")
	}
	if hasUnconditionalRequiresReplaceModifier(bandwidthPackageId.PlanModifiers) {
		t.Error("bandwidth_package_id must use RequiresReplaceIfConfigured, not an unconditional RequiresReplace")
	}
}

// hasRequiresReplaceModifier reports whether any modifier announces a
// recreation; an unconditional RequiresReplace and RequiresReplaceIfConfigured
// both do (the latter adds the configuration condition).
func hasRequiresReplaceModifier(modifiers []planmodifier.String) bool {
	for _, modifier := range modifiers {
		if strings.Contains(modifier.Description(context.Background()), "destroy and recreate") {
			return true
		}
	}

	return false
}

// hasUnconditionalRequiresReplaceModifier reports whether the list contains a
// modifier whose description does not mention the configuration condition,
// i.e. a plain RequiresReplace.
func hasUnconditionalRequiresReplaceModifier(modifiers []planmodifier.String) bool {
	for _, modifier := range modifiers {
		description := modifier.Description(context.Background())
		if strings.Contains(description, "destroy and recreate") && !strings.Contains(description, "configured") {
			return true
		}
	}

	return false
}

// TestAlbLoadBalancerReadRecordsCloudBandwidthPackageId verifies Read keeps the
// cloud-answered bandwidth package id in state (an out-of-band attachment is
// the normal source of that value), while an empty answer still normalizes to
// null.
func TestAlbLoadBalancerReadRecordsCloudBandwidthPackageId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	detail := albLoadBalancerTestDetail()
	detail.LoadBalancerBillingConfig = &albv20251030.LoadBalancerBillingConfig{
		ChargeType:         albLoadBalancerStr(albLoadBalancerTestChargeType),
		BandwidthPackageId: albLoadBalancerStr("bwp-hfc2j9ho"),
	}
	stubAlbLoadBalancerDetail(patches, albClient, detail)

	model := albLoadBalancerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svallb.AlbLoadBalancerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var billingConfig svallb.AlbLoadBalancerBillingConfigModel
	if diags := got.LoadBalancerBillingConfig.As(context.Background(), &billingConfig, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("failed to read back the billing config: %v", diags.Errors())
	}
	if billingConfig.BandwidthPackageId.ValueString() != "bwp-hfc2j9ho" {
		t.Errorf("bandwidth_package_id = %q, want the cloud value %q", billingConfig.BandwidthPackageId.ValueString(), "bwp-hfc2j9ho")
	}
}

// TestAlbLoadBalancerCreateOmittedBandwidthPackageIdAdoptsCloud verifies the
// apply read-back: when the configuration omits bandwidth_package_id it is
// planned unknown (Optional+Computed) and must adopt the cloud answer instead
// of persisting an unknown value (or leaving it null while the cloud holds the
// bound package id).
func TestAlbLoadBalancerCreateOmittedBandwidthPackageIdAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(albClient, "CreateLoadBalancerWithContext", func(_ context.Context, req *albv20251030.CreateLoadBalancerRequest) (*albv20251030.CreateLoadBalancerResponse, error) {
		return &albv20251030.CreateLoadBalancerResponse{Response: &albv20251030.CreateLoadBalancerResponseParams{
			LoadBalancerId: albLoadBalancerStr(albLoadBalancerTestId),
			RequestId:      albLoadBalancerStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "SetLoadBalancerSecurityGroupsWithContext", func(_ context.Context, req *albv20251030.SetLoadBalancerSecurityGroupsRequest) (*albv20251030.SetLoadBalancerSecurityGroupsResponse, error) {
		return &albv20251030.SetLoadBalancerSecurityGroupsResponse{Response: &albv20251030.SetLoadBalancerSecurityGroupsResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerModificationProtectionWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerModificationProtectionRequest) (*albv20251030.ModifyLoadBalancerModificationProtectionResponse, error) {
		return &albv20251030.ModifyLoadBalancerModificationProtectionResponse{Response: &albv20251030.ModifyLoadBalancerModificationProtectionResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	detail := albLoadBalancerTestDetail()
	detail.LoadBalancerBillingConfig = &albv20251030.LoadBalancerBillingConfig{
		ChargeType:         albLoadBalancerStr(albLoadBalancerTestChargeType),
		BandwidthPackageId: albLoadBalancerStr("bwp-hfc2j9ho"),
	}
	stubAlbLoadBalancerDetail(patches, albClient, detail)

	planModel := albLoadBalancerTestModel()
	planModel.LoadBalancerBillingConfig = albLoadBalancerTestBillingConfigWith(types.StringUnknown())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, planModel)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, planModel)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svallb.AlbLoadBalancerResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var billingConfig svallb.AlbLoadBalancerBillingConfigModel
	if diags := got.LoadBalancerBillingConfig.As(context.Background(), &billingConfig, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("failed to read back the billing config: %v", diags.Errors())
	}
	if billingConfig.BandwidthPackageId.IsUnknown() || billingConfig.BandwidthPackageId.IsNull() ||
		billingConfig.BandwidthPackageId.ValueString() != "bwp-hfc2j9ho" {
		t.Errorf("bandwidth_package_id = %v, want the cloud value %q (planned unknown)", billingConfig.BandwidthPackageId, "bwp-hfc2j9ho")
	}
}

// albLoadBalancerTestModelWithoutProtections returns the fixture model with
// both protection blocks null (the "never configured" shape).
func albLoadBalancerTestModelWithoutProtections() svallb.AlbLoadBalancerResourceModel {
	m := albLoadBalancerTestModel()
	m.DeletionProtection = types.ObjectNull(albLoadBalancerTestDeletionProtectionAttrTypes())
	m.ModificationProtection = types.ObjectNull(albLoadBalancerTestModificationProtectionAttrTypes())
	return m
}

// TestAlbLoadBalancerUpdateProtectionRemovalDisables verifies that REMOVING a
// protection block from the configuration (config null, state holding the
// prior cloud value, plan equal to the state through UseStateForUnknown)
// issues an explicit disable - the removal must not be a silent no-op
// (verified on the real cloud: the bare-Equal guard kept the protection
// enabled with no plan diff at all).
func TestAlbLoadBalancerUpdateProtectionRemovalDisables(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyLoadBalancerModificationProtectionRequest
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerModificationProtectionWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerModificationProtectionRequest) (*albv20251030.ModifyLoadBalancerModificationProtectionResponse, error) {
		captured = req

		return &albv20251030.ModifyLoadBalancerModificationProtectionResponse{Response: &albv20251030.ModifyLoadBalancerModificationProtectionResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	var capturedAttributes *albv20251030.ModifyLoadBalancerAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerAttributesRequest) (*albv20251030.ModifyLoadBalancerAttributesResponse, error) {
		capturedAttributes = req

		return &albv20251030.ModifyLoadBalancerAttributesResponse{Response: &albv20251030.ModifyLoadBalancerAttributesResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	stubAlbLoadBalancerDetail(patches, albClient, albLoadBalancerTestDetail())

	// Plan mirrors the state exactly (UseStateForUnknown keeps the prior
	// values), but the CONFIG omits both blocks: the user removed them.
	stateModel := albLoadBalancerTestModel()
	stateModel.DeletionProtection = types.ObjectValueMust(albLoadBalancerTestDeletionProtectionAttrTypes(), map[string]attr.Value{
		"deletion_protection_enabled": types.BoolValue(true),
		"reason":                      types.StringValue("protected by terraform"),
	})
	stateModel.ModificationProtection = types.ObjectValueMust(albLoadBalancerTestModificationProtectionAttrTypes(), map[string]attr.Value{
		"modification_protection_enabled": types.BoolValue(true),
		"operator_uin":                    types.StringValue(albLoadBalancerTestOperatorUin),
		"reason":                          types.StringValue("protected by terraform"),
	})
	configModel := albLoadBalancerTestModelWithoutProtections()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Config: ctx.config(t, configModel),
			Plan:   ctx.plan(t, stateModel),
			State:  ctx.state(t, stateModel),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyLoadBalancerModificationProtection request is nil: removal was a silent no-op")
	}
	if captured.ModificationProtectionEnabled == nil || *captured.ModificationProtectionEnabled {
		t.Errorf("modification protection request enabled = %v, want false (explicit disable)", captured.ModificationProtectionEnabled)
	}
	if captured.Reason == nil || *captured.Reason == "" {
		t.Error("modification protection disable must carry a non-empty reason (the API requires 1~255 characters)")
	}

	if capturedAttributes == nil {
		t.Fatal("ModifyLoadBalancerAttributes request is nil: deletion protection removal was a silent no-op")
	}
	if capturedAttributes.DeletionProtection == nil || capturedAttributes.DeletionProtection.DeletionProtectionEnabled == nil || *capturedAttributes.DeletionProtection.DeletionProtectionEnabled {
		t.Errorf("deletion protection request = %v, want an explicit disable (DeletionProtectionEnabled=false)", capturedAttributes.DeletionProtection)
	}
}

// TestAlbLoadBalancerUpdateNoProtectionsNoWrites verifies that a plan whose
// protection blocks are null in BOTH config and state (never configured)
// calls no protection write API - the "unset on both sides" path must stay a
// no-op and not turn into a permanent write loop.
func TestAlbLoadBalancerUpdateNoProtectionsNoWrites(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := patchAlbLoadBalancerSdkClient(patches, ctx.client)

	protectionCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerModificationProtectionWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerModificationProtectionRequest) (*albv20251030.ModifyLoadBalancerModificationProtectionResponse, error) {
		protectionCalls++
		return &albv20251030.ModifyLoadBalancerModificationProtectionResponse{Response: &albv20251030.ModifyLoadBalancerModificationProtectionResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	attributesCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerAttributesWithContext", func(_ context.Context, req *albv20251030.ModifyLoadBalancerAttributesRequest) (*albv20251030.ModifyLoadBalancerAttributesResponse, error) {
		attributesCalls++
		return &albv20251030.ModifyLoadBalancerAttributesResponse{Response: &albv20251030.ModifyLoadBalancerAttributesResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	stubAlbLoadBalancerDetail(patches, albClient, albLoadBalancerTestDetail())

	bothNull := albLoadBalancerTestModelWithoutProtections()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, bothNull)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Config: ctx.config(t, bothNull),
			Plan:   ctx.plan(t, bothNull),
			State:  ctx.state(t, bothNull),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if protectionCalls != 0 {
		t.Errorf("ModifyLoadBalancerModificationProtection was called %d time(s) for a never-configured resource, want 0", protectionCalls)
	}
	if attributesCalls != 0 {
		t.Errorf("ModifyLoadBalancerAttributes was called %d time(s) for a never-configured resource, want 0", attributesCalls)
	}
}
