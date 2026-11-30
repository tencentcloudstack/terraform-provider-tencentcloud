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
	svaclb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albLoadBalancerTestId         = "alb-12345678"
	albLoadBalancerTestName       = "tf-test-alb"
	albLoadBalancerTestRenamed    = "tf-test-alb-renamed"
	albLoadBalancerTestNormalized = "tf-test-alb-normalized"
	albLoadBalancerTestVpcId      = "vpc-12345678"
	albLoadBalancerTestSubnetId   = "subnet-12345678"
	albLoadBalancerTestZoneId     = "ap-guangzhou-1"
	albLoadBalancerTestTagKey     = "environment"
	albLoadBalancerTestTagValue   = "test"
)

func albLoadBalancerStr(v string) *string { return &v }

func albLoadBalancerBillingConfigValue(chargeType string) types.Object {
	return types.ObjectValueMust(
		map[string]attr.Type{
			"charge_type":          types.StringType,
			"bandwidth_package_id": types.StringType,
		},
		map[string]attr.Value{
			"charge_type":          types.StringValue(chargeType),
			"bandwidth_package_id": types.StringNull(),
		},
	)
}

func albLoadBalancerZoneMappingValue() types.Object {
	objType := types.ObjectType{AttrTypes: map[string]attr.Type{
		"subnet_id":             types.StringType,
		"zone_id":               types.StringType,
		"load_balancer_address": types.ObjectType{AttrTypes: albLoadBalancerAddressAttrTypesTest()},
	}}
	return types.ObjectValueMust(objType.AttrTypes, map[string]attr.Value{
		"subnet_id":             types.StringValue(albLoadBalancerTestSubnetId),
		"zone_id":               types.StringValue(albLoadBalancerTestZoneId),
		"load_balancer_address": types.ObjectNull(albLoadBalancerAddressAttrTypesTest()),
	})
}

func albLoadBalancerAddressAttrTypesTest() map[string]attr.Type {
	ipObjType := types.ObjectType{AttrTypes: map[string]attr.Type{
		"address":    types.StringType,
		"address_id": types.StringType,
	}}
	return map[string]attr.Type{
		"ipv4_address": types.ListType{ElemType: ipObjType},
		"ipv6_address": types.ListType{ElemType: ipObjType},
	}
}

func albLoadBalancerZoneMappingsValue() types.List {
	return types.ListValueMust(
		types.ObjectType{AttrTypes: map[string]attr.Type{
			"subnet_id":             types.StringType,
			"zone_id":               types.StringType,
			"load_balancer_address": types.ObjectType{AttrTypes: albLoadBalancerAddressAttrTypesTest()},
		}},
		[]attr.Value{albLoadBalancerZoneMappingValue()},
	)
}

func albLoadBalancerDeleteProtectionValue() types.Object {
	return types.ObjectValueMust(
		map[string]attr.Type{
			"deletion_protection_enabled": types.BoolType,
			"reason":                      types.StringType,
		},
		map[string]attr.Value{
			"deletion_protection_enabled": types.BoolValue(false),
			"reason":                      types.StringNull(),
		},
	)
}

func albLoadBalancerTagsValue() types.List {
	return types.ListValueMust(
		types.ObjectType{AttrTypes: map[string]attr.Type{
			"tag_key":   types.StringType,
			"tag_value": types.StringType,
		}},
		[]attr.Value{
			types.ObjectValueMust(
				map[string]attr.Type{
					"tag_key":   types.StringType,
					"tag_value": types.StringType,
				},
				map[string]attr.Value{
					"tag_key":   types.StringValue(albLoadBalancerTestTagKey),
					"tag_value": types.StringValue(albLoadBalancerTestTagValue),
				},
			),
		},
	)
}

// albLoadBalancerTestModel builds a fully-populated model. Every unset field
// carries an explicit typed null so tfsdk Plan/State reflection works.
func albLoadBalancerTestModel() svaclb.AlbLoadBalancerResourceModel {
	return svaclb.AlbLoadBalancerResourceModel{
		Id:                        types.StringValue(albLoadBalancerTestId),
		AddressType:               types.StringValue("Internet"),
		LoadBalancerBillingConfig: albLoadBalancerBillingConfigValue("POSTPAID_BY_HOUR"),
		VpcId:                     types.StringValue(albLoadBalancerTestVpcId),
		ZoneMappings:              albLoadBalancerZoneMappingsValue(),
		AddressIpVersion:          types.StringValue("IPv4"),
		ClientToken:               types.StringNull(),
		DeleteProtection:          albLoadBalancerDeleteProtectionValue(),
		DryRun:                    types.BoolNull(),
		InternetAddressType:       types.StringNull(),
		LoadBalancerName:          types.StringValue(albLoadBalancerTestName),
		Tags:                      albLoadBalancerTagsValue(),
	}
}

func albLoadBalancerTestDetail(name string) *albv20251030.LoadBalancerDetail {
	return &albv20251030.LoadBalancerDetail{
		LoadBalancerId:   albLoadBalancerStr(albLoadBalancerTestId),
		LoadBalancerName: albLoadBalancerStr(name),
		AddressType:      albLoadBalancerStr("Internet"),
		VpcId:            albLoadBalancerStr(albLoadBalancerTestVpcId),
		AddressIpVersion: albLoadBalancerStr("IPv4"),
		LoadBalancerBillingConfig: &albv20251030.LoadBalancerBillingConfig{
			ChargeType: albLoadBalancerStr("POSTPAID_BY_HOUR"),
		},
		ZoneMappings: []*albv20251030.ZoneMappingInfo{
			{
				SubnetId: albLoadBalancerStr(albLoadBalancerTestSubnetId),
				ZoneId:   albLoadBalancerStr(albLoadBalancerTestZoneId),
			},
		},
		Tags: []*albv20251030.TagInfo{
			{TagKey: albLoadBalancerStr(albLoadBalancerTestTagKey), TagValue: albLoadBalancerStr(albLoadBalancerTestTagValue)},
		},
	}
}

func albLoadBalancerPatchClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	return albClient
}

type albLoadBalancerTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbLoadBalancerTestContext(t *testing.T) *albLoadBalancerTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}
	res := svaclb.NewAlbLoadBalancerResource()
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

func (c *albLoadBalancerTestContext) plan(t *testing.T, m svaclb.AlbLoadBalancerResourceModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}
	return plan
}

func (c *albLoadBalancerTestContext) state(t *testing.T, m svaclb.AlbLoadBalancerResourceModel) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}
	return state
}

func TestAlbLoadBalancerMetadata(t *testing.T) {
	var resp resource.MetadataResponse
	svaclb.NewAlbLoadBalancerResource().Metadata(context.Background(), resource.MetadataRequest{}, &resp)
	if resp.TypeName != "tencentcloud_alb_load_balancer" {
		t.Errorf("Metadata.TypeName = %q, want %q", resp.TypeName, "tencentcloud_alb_load_balancer")
	}
}

func TestAlbLoadBalancerCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := albLoadBalancerPatchClient(patches, ctx.client)

	var captured *albv20251030.CreateLoadBalancerRequest
	patches.ApplyMethodFunc(albClient, "CreateLoadBalancer", func(req *albv20251030.CreateLoadBalancerRequest) (*albv20251030.CreateLoadBalancerResponse, error) {
		captured = req
		return &albv20251030.CreateLoadBalancerResponse{Response: &albv20251030.CreateLoadBalancerResponseParams{
			LoadBalancerId: albLoadBalancerStr(albLoadBalancerTestId),
			RequestId:      albLoadBalancerStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetail", func(req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return &albv20251030.DescribeLoadBalancerDetailResponse{Response: &albv20251030.DescribeLoadBalancerDetailResponseParams{
			LoadBalancerDetail: albLoadBalancerTestDetail(albLoadBalancerTestName),
			RequestId:          albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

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
	if captured.AddressType == nil || *captured.AddressType != "Internet" {
		t.Errorf("create request address_type = %v, want Internet", captured.AddressType)
	}
	if captured.VpcId == nil || *captured.VpcId != albLoadBalancerTestVpcId {
		t.Errorf("create request vpc_id = %v, want %q", captured.VpcId, albLoadBalancerTestVpcId)
	}
	if captured.LoadBalancerBillingConfig == nil || captured.LoadBalancerBillingConfig.ChargeType == nil || *captured.LoadBalancerBillingConfig.ChargeType != "POSTPAID_BY_HOUR" {
		t.Errorf("create request billing config not passed correctly")
	}
	if len(captured.ZoneMappings) != 1 || captured.ZoneMappings[0].SubnetId == nil || *captured.ZoneMappings[0].SubnetId != albLoadBalancerTestSubnetId {
		t.Errorf("create request zone_mappings not passed correctly")
	}
	if len(captured.Tags) != 1 || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != albLoadBalancerTestTagKey {
		t.Errorf("create request tags not passed correctly")
	}

	var got svaclb.AlbLoadBalancerResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albLoadBalancerTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), albLoadBalancerTestId)
	}
}

func TestAlbLoadBalancerCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := albLoadBalancerPatchClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateLoadBalancer", func(req *albv20251030.CreateLoadBalancerRequest) (*albv20251030.CreateLoadBalancerResponse, error) {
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

func TestAlbLoadBalancerCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := albLoadBalancerPatchClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateLoadBalancer", func(req *albv20251030.CreateLoadBalancerRequest) (*albv20251030.CreateLoadBalancerResponse, error) {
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

func TestAlbLoadBalancerReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := albLoadBalancerPatchClient(patches, ctx.client)

	var gotId string
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetail", func(req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		if req.LoadBalancerId != nil {
			gotId = *req.LoadBalancerId
		}
		return &albv20251030.DescribeLoadBalancerDetailResponse{Response: &albv20251030.DescribeLoadBalancerDetailResponseParams{
			LoadBalancerDetail: albLoadBalancerTestDetail(albLoadBalancerTestName),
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
	if gotId != albLoadBalancerTestId {
		t.Errorf("DescribeLoadBalancerDetail called with %q, want %q", gotId, albLoadBalancerTestId)
	}

	var got svaclb.AlbLoadBalancerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.LoadBalancerName.ValueString() != albLoadBalancerTestName {
		t.Errorf("load_balancer_name = %q, want %q", got.LoadBalancerName.ValueString(), albLoadBalancerTestName)
	}
}

func TestAlbLoadBalancerReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := albLoadBalancerPatchClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetail", func(req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return &albv20251030.DescribeLoadBalancerDetailResponse{Response: &albv20251030.DescribeLoadBalancerDetailResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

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

func TestAlbLoadBalancerReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := albLoadBalancerPatchClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetail", func(req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return nil, fmt.Errorf("read failed")
	})

	model := albLoadBalancerTestModel()
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should surface an API error")
	}
}

func TestAlbLoadBalancerUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := albLoadBalancerPatchClient(patches, ctx.client)

	var captured *albv20251030.ModifyLoadBalancerAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerAttributes", func(req *albv20251030.ModifyLoadBalancerAttributesRequest) (*albv20251030.ModifyLoadBalancerAttributesResponse, error) {
		captured = req
		return &albv20251030.ModifyLoadBalancerAttributesResponse{Response: &albv20251030.ModifyLoadBalancerAttributesResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetail", func(req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return &albv20251030.DescribeLoadBalancerDetailResponse{Response: &albv20251030.DescribeLoadBalancerDetailResponseParams{
			LoadBalancerDetail: albLoadBalancerTestDetail(albLoadBalancerTestNormalized),
			RequestId:          albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	stateModel := albLoadBalancerTestModel()
	planModel := albLoadBalancerTestModel()
	planModel.LoadBalancerName = types.StringValue(albLoadBalancerTestRenamed)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planModel),
		State: ctx.state(t, stateModel),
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
	if captured.LoadBalancerName == nil || *captured.LoadBalancerName != albLoadBalancerTestRenamed {
		t.Errorf("update request load_balancer_name = %v, want %q", captured.LoadBalancerName, albLoadBalancerTestRenamed)
	}

	var got svaclb.AlbLoadBalancerResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.LoadBalancerName.ValueString() != albLoadBalancerTestNormalized {
		t.Errorf("load_balancer_name = %q, want the read-back cloud value %q", got.LoadBalancerName.ValueString(), albLoadBalancerTestNormalized)
	}
}

func TestAlbLoadBalancerUpdateNoChangeSkipsWrite(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := albLoadBalancerPatchClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyLoadBalancerAttributes", func(req *albv20251030.ModifyLoadBalancerAttributesRequest) (*albv20251030.ModifyLoadBalancerAttributesResponse, error) {
		modifyCalls++
		return nil, fmt.Errorf("the modify API must not be called")
	})
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetail", func(req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return &albv20251030.DescribeLoadBalancerDetailResponse{Response: &albv20251030.DescribeLoadBalancerDetailResponseParams{
			LoadBalancerDetail: albLoadBalancerTestDetail(albLoadBalancerTestName),
			RequestId:          albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	model := albLoadBalancerTestModel()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, model)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, model),
		State: ctx.state(t, model),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyLoadBalancerAttributes was called %d time(s) for a no-change update", modifyCalls)
	}
}

func TestAlbLoadBalancerDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := albLoadBalancerPatchClient(patches, ctx.client)

	var captured *albv20251030.DeleteLoadBalancersRequest
	patches.ApplyMethodFunc(albClient, "DeleteLoadBalancers", func(req *albv20251030.DeleteLoadBalancersRequest) (*albv20251030.DeleteLoadBalancersResponse, error) {
		captured = req
		return &albv20251030.DeleteLoadBalancersResponse{Response: &albv20251030.DeleteLoadBalancersResponseParams{
			RequestId: albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	model := albLoadBalancerTestModel()
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteLoadBalancers request is nil")
	}
	if len(captured.LoadBalancerIds) != 1 || captured.LoadBalancerIds[0] == nil || *captured.LoadBalancerIds[0] != albLoadBalancerTestId {
		t.Errorf("delete request load_balancer_ids = %v, want [%q]", captured.LoadBalancerIds, albLoadBalancerTestId)
	}
}

// TestAlbLoadBalancerReadKeepsUnsetNestedFieldsNull is a regression test for
// the flatten logic: when the cloud omits an optional nested field that was
// never configured, Read must keep it null in state. Synthesizing an empty
// object/list ("was null, but now {}"/"[]") breaks the post-apply consistency
// check.
func TestAlbLoadBalancerReadKeepsUnsetNestedFieldsNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbLoadBalancerTestContext(t)
	albClient := albLoadBalancerPatchClient(patches, ctx.client)

	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetail", func(req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		detail := albLoadBalancerTestDetail(albLoadBalancerTestName)
		// The cloud omits these optional fields.
		detail.LoadBalancerBillingConfig = &albv20251030.LoadBalancerBillingConfig{ChargeType: albLoadBalancerStr("POSTPAID_BY_HOUR")}
		detail.DeletionProtection = nil
		detail.Tags = nil
		return &albv20251030.DescribeLoadBalancerDetailResponse{Response: &albv20251030.DescribeLoadBalancerDetailResponseParams{
			LoadBalancerDetail: detail,
			RequestId:          albLoadBalancerStr("fake-request-id"),
		}}, nil
	})

	model := albLoadBalancerTestModel()
	// Simulate a configuration where these optional fields were never set.
	model.DeleteProtection = types.ObjectNull(map[string]attr.Type{
		"deletion_protection_enabled": types.BoolType,
		"reason":                      types.StringType,
	})
	model.Tags = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svaclb.AlbLoadBalancerResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.DeleteProtection.IsNull() {
		t.Errorf("delete_protection = %v, want null when cloud omitted it and it was never configured", got.DeleteProtection)
	}
	if !got.Tags.IsNull() {
		t.Errorf("tags = %v, want null when cloud omitted it and it was never configured", got.Tags)
	}
}
