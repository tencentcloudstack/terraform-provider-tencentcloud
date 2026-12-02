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
	svalb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albTargetGroupTestId      = "lbtg-12345678"
	albTargetGroupTestName    = "tf-example-target-group"
	albTargetGroupTestVpcId   = "vpc-12345"
	albTargetGroupTestTagKey  = "env"
	albTargetGroupTestTagVal  = "test"
	albTargetGroupTestDrifted = "tf-example-drifted"
)

func albTargetGroupStr(v string) *string { return &v }

func albTargetGroupBool(v bool) *bool { return &v }

func albTargetGroupTestItem() *albv20251030.TargetGroupOutput {
	return &albv20251030.TargetGroupOutput{
		TargetGroupId:      albTargetGroupStr(albTargetGroupTestId),
		TargetGroupName:    albTargetGroupStr(albTargetGroupTestName),
		TargetType:         albTargetGroupStr("Instance"),
		VpcId:              albTargetGroupStr(albTargetGroupTestVpcId),
		KeepaliveEnabled:   albTargetGroupBool(true),
		Protocol:           albTargetGroupStr("HTTP"),
		SchedulerAlgorithm: albTargetGroupStr("wrr"),
		Tags: []*albv20251030.TagInfo{
			{
				TagKey:   albTargetGroupStr(albTargetGroupTestTagKey),
				TagValue: albTargetGroupStr(albTargetGroupTestTagVal),
			},
		},
	}
}

// albTargetGroupTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an explicit typed null value.
func albTargetGroupTestModel() svalb.AlbTargetGroupResourceModel {
	return svalb.AlbTargetGroupResourceModel{
		Id:                  types.StringValue(albTargetGroupTestId),
		TargetType:          types.StringValue("Instance"),
		VpcId:               types.StringValue(albTargetGroupTestVpcId),
		DryRun:              types.BoolNull(),
		HealthCheckConfig:   types.ObjectNull(svalb.AlbTargetGroupHealthCheckConfigAttrTypes()),
		KeepaliveEnabled:    types.BoolValue(true),
		Protocol:            types.StringValue("HTTP"),
		SchedulerAlgorithm:  types.StringValue("wrr"),
		StickySessionConfig: types.ObjectNull(svalb.AlbTargetGroupStickySessionConfigAttrTypes()),
		Tags: types.SetValueMust(
			types.ObjectType{AttrTypes: svalb.AlbTargetGroupTagAttrTypes()},
			[]attr.Value{
				types.ObjectValueMust(svalb.AlbTargetGroupTagAttrTypes(), map[string]attr.Value{
					"tag_key":   types.StringValue(albTargetGroupTestTagKey),
					"tag_value": types.StringValue(albTargetGroupTestTagVal),
				}),
			},
		),
		TargetGroupName: types.StringValue(albTargetGroupTestName),
	}
}

// assertAlbTargetGroupModel asserts the refreshed user-facing fields.
func assertAlbTargetGroupModel(t *testing.T, m svalb.AlbTargetGroupResourceModel) {
	t.Helper()

	if m.Id.ValueString() != albTargetGroupTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), albTargetGroupTestId)
	}
	if m.TargetGroupName.ValueString() != albTargetGroupTestName {
		t.Errorf("target_group_name = %q, want %q", m.TargetGroupName.ValueString(), albTargetGroupTestName)
	}
	if m.TargetType.ValueString() != "Instance" {
		t.Errorf("target_type = %q, want Instance", m.TargetType.ValueString())
	}
	if m.VpcId.ValueString() != albTargetGroupTestVpcId {
		t.Errorf("vpc_id = %q, want %q", m.VpcId.ValueString(), albTargetGroupTestVpcId)
	}
}

// patchAlbTargetGroupSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods each test patches.
func patchAlbTargetGroupSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)
	return albClient
}

// stubAlbTargetGroupDescribe stubs the describe API with the given item.
func stubAlbTargetGroupDescribe(patches *gomonkey.Patches, albClient *albv20251030.Client, item *albv20251030.TargetGroupOutput) {
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroups", func(req *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		items := []*albv20251030.TargetGroupOutput{}
		if item != nil {
			items = append(items, item)
		}
		return &albv20251030.DescribeTargetGroupsResponse{Response: &albv20251030.DescribeTargetGroupsResponseParams{
			TargetGroups: items,
			RequestId:    albTargetGroupStr("fake-request-id"),
		}}, nil
	})
}

type albTargetGroupTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbTargetGroupTestContext(t *testing.T) *albTargetGroupTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svalb.NewAlbTargetGroupResource()
	configured, ok := res.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithConfigure")
	}

	var configureResp resource.ConfigureResponse
	configured.Configure(context.Background(), resource.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: client}}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("failed to configure resource: %v", configureResp.Diagnostics.Errors())
	}

	var schemaResp resource.SchemaResponse
	res.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("failed to build schema: %v", schemaResp.Diagnostics.Errors())
	}

	return &albTargetGroupTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *albTargetGroupTestContext) plan(t *testing.T, m svalb.AlbTargetGroupResourceModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}
	return plan
}

func (c *albTargetGroupTestContext) state(t *testing.T, m svalb.AlbTargetGroupResourceModel) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}
	return state
}

// TestAlbTargetGroupCreateSuccess verifies Create sends all request fields,
// tracks the returned id and refreshes the state.
func TestAlbTargetGroupCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	var captured *albv20251030.CreateTargetGroupRequest
	patches.ApplyMethodFunc(albClient, "CreateTargetGroup", func(req *albv20251030.CreateTargetGroupRequest) (*albv20251030.CreateTargetGroupResponse, error) {
		captured = req
		return &albv20251030.CreateTargetGroupResponse{Response: &albv20251030.CreateTargetGroupResponseParams{
			TargetGroupId: albTargetGroupStr(albTargetGroupTestId),
			RequestId:     albTargetGroupStr("fake-request-id"),
		}}, nil
	})
	stubAlbTargetGroupDescribe(patches, albClient, albTargetGroupTestItem())

	model := albTargetGroupTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateTargetGroup request is nil")
	}
	if captured.TargetType == nil || *captured.TargetType != "Instance" {
		t.Errorf("create request target_type = %v, want Instance", captured.TargetType)
	}
	if captured.VpcId == nil || *captured.VpcId != albTargetGroupTestVpcId {
		t.Errorf("create request vpc_id = %v, want %q", captured.VpcId, albTargetGroupTestVpcId)
	}
	if captured.TargetGroupName == nil || *captured.TargetGroupName != albTargetGroupTestName {
		t.Errorf("create request target_group_name = %v, want %q", captured.TargetGroupName, albTargetGroupTestName)
	}
	if len(captured.Tags) != 1 || captured.Tags[0] == nil || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != albTargetGroupTestTagKey {
		t.Errorf("create request tags = %v, want one tag with key %q", captured.Tags, albTargetGroupTestTagKey)
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbTargetGroupModel(t, got)
}

// TestAlbTargetGroupCreateEmptyId verifies Create fails when the API returns no id.
func TestAlbTargetGroupCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateTargetGroup", func(req *albv20251030.CreateTargetGroupRequest) (*albv20251030.CreateTargetGroupResponse, error) {
		return &albv20251030.CreateTargetGroupResponse{Response: &albv20251030.CreateTargetGroupResponseParams{
			RequestId: albTargetGroupStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albTargetGroupTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty target group id")
	}
}

// TestAlbTargetGroupCreateApiError verifies API failures surface as errors.
func TestAlbTargetGroupCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "CreateTargetGroup", func(req *albv20251030.CreateTargetGroupRequest) (*albv20251030.CreateTargetGroupResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, albTargetGroupTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbTargetGroupReadSuccess verifies Read refreshes the leaf fields.
func TestAlbTargetGroupReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	var gotId string
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroups", func(req *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		if len(req.TargetGroupIds) == 1 && req.TargetGroupIds[0] != nil {
			gotId = *req.TargetGroupIds[0]
		}
		return &albv20251030.DescribeTargetGroupsResponse{Response: &albv20251030.DescribeTargetGroupsResponseParams{
			TargetGroups: []*albv20251030.TargetGroupOutput{albTargetGroupTestItem()},
			RequestId:    albTargetGroupStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	if gotId != albTargetGroupTestId {
		t.Errorf("DescribeTargetGroups called with %q, want %q", gotId, albTargetGroupTestId)
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAlbTargetGroupModel(t, got)
}

// TestAlbTargetGroupReadNotFound verifies a missing cloud object removes state.
func TestAlbTargetGroupReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)
	stubAlbTargetGroupDescribe(patches, albClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Fatal("Read should remove the resource from state when it is not found")
	}
}

// TestAlbTargetGroupReadApiError verifies describe errors surface as errors.
func TestAlbTargetGroupReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeTargetGroups", func(req *albv20251030.DescribeTargetGroupsRequest) (*albv20251030.DescribeTargetGroupsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albTargetGroupTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
}

// TestAlbTargetGroupUpdateSuccess verifies Update sends changed attributes and
// persists the cloud-reported name.
func TestAlbTargetGroupUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	var captured *albv20251030.ModifyTargetGroupAttributesRequest
	patches.ApplyMethodFunc(albClient, "ModifyTargetGroupAttributes", func(req *albv20251030.ModifyTargetGroupAttributesRequest) (*albv20251030.ModifyTargetGroupAttributesResponse, error) {
		captured = req
		return &albv20251030.ModifyTargetGroupAttributesResponse{Response: &albv20251030.ModifyTargetGroupAttributesResponseParams{
			RequestId: albTargetGroupStr("fake-request-id"),
		}}, nil
	})

	cloudItem := albTargetGroupTestItem()
	cloudItem.TargetGroupName = albTargetGroupStr(albTargetGroupTestDrifted)
	stubAlbTargetGroupDescribe(patches, albClient, cloudItem)

	plannedModel := albTargetGroupTestModel()
	plannedModel.TargetGroupName = types.StringValue(albTargetGroupTestDrifted)
	stateModel := albTargetGroupTestModel()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, plannedModel),
		State: ctx.state(t, stateModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if captured == nil || captured.TargetGroupId == nil || *captured.TargetGroupId != albTargetGroupTestId {
		t.Errorf("modify request target_group_id = %v, want %q", captured, albTargetGroupTestId)
	}
	if captured == nil || captured.TargetGroupName == nil || *captured.TargetGroupName != albTargetGroupTestDrifted {
		t.Error("modify request did not carry the planned target_group_name")
	}

	var got svalb.AlbTargetGroupResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.TargetGroupName.ValueString() != albTargetGroupTestDrifted {
		t.Errorf("target_group_name = %q, want %q", got.TargetGroupName.ValueString(), albTargetGroupTestDrifted)
	}
}

// TestAlbTargetGroupUpdateNoChange verifies an unchanged plan does not call the
// write API, while the read-back still runs.
func TestAlbTargetGroupUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(albClient, "ModifyTargetGroupAttributes", func(req *albv20251030.ModifyTargetGroupAttributesRequest) (*albv20251030.ModifyTargetGroupAttributesResponse, error) {
		modifyCalls++
		return nil, fmt.Errorf("the modify API must not be called")
	})
	stubAlbTargetGroupDescribe(patches, albClient, albTargetGroupTestItem())

	model := albTargetGroupTestModel()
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
		t.Errorf("ModifyTargetGroupAttributes was called %d time(s) for an unchanged plan", modifyCalls)
	}
}

// TestAlbTargetGroupDeleteSuccess verifies Delete sends the tracked id.
func TestAlbTargetGroupDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbTargetGroupTestContext(t)
	albClient := patchAlbTargetGroupSdkClient(patches, ctx.client)

	var captured *albv20251030.DeleteTargetGroupsRequest
	patches.ApplyMethodFunc(albClient, "DeleteTargetGroups", func(req *albv20251030.DeleteTargetGroupsRequest) (*albv20251030.DeleteTargetGroupsResponse, error) {
		captured = req
		return &albv20251030.DeleteTargetGroupsResponse{Response: &albv20251030.DeleteTargetGroupsResponseParams{
			RequestId: albTargetGroupStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	deleteResp.State = ctx.state(t, albTargetGroupTestModel())
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albTargetGroupTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
	if captured == nil {
		t.Fatal("DeleteTargetGroups request is nil")
	}
	if len(captured.TargetGroupIds) != 1 || captured.TargetGroupIds[0] == nil || *captured.TargetGroupIds[0] != albTargetGroupTestId {
		t.Errorf("delete request target_group_ids = %v, want [%q]", captured.TargetGroupIds, albTargetGroupTestId)
	}
}
