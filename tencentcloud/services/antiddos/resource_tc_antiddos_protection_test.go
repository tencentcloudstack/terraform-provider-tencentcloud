package antiddos_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tftypes "github.com/hashicorp/terraform-plugin-go/tftypes"
	antiddosv20250903 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/antiddos/v20250903"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcantiddos "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/antiddos"
)

const (
	antiddosProtectionTestId             = "bgp-12345"
	antiddosProtectionTestName           = "tf-example-protection"
	antiddosProtectionTestRenamedName    = "tf-example-protection-renamed"
	antiddosProtectionTestNormalizedName = "tf-example-protection-normalized"
	antiddosProtectionTestLevel          = "advanced"
	antiddosProtectionTestTagKey         = "env"
	antiddosProtectionTestTagValue       = "test"
	antiddosProtectionTestDriftedTagKey  = "env"
	antiddosProtectionTestDriftedTagVal  = "drifted"
)

func antiddosProtectionStr(v string) *string { return &v }

// antiddosProtectionTagAttrTypes mirrors the attribute types of one `tags`
// element declared by the resource schema.
func antiddosProtectionTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// antiddosProtectionTagsValue builds the `tags` attribute value.
func antiddosProtectionTagsValue(t *testing.T, key, value string) types.List {
	t.Helper()

	tagValue, diags := types.ObjectValue(antiddosProtectionTagAttrTypes(), map[string]attr.Value{
		"tag_key":   types.StringValue(key),
		"tag_value": types.StringValue(value),
	})
	if diags.HasError() {
		t.Fatalf("failed to build tags element: %v", diags.Errors())
	}

	listValue, listDiags := types.ListValue(types.ObjectType{AttrTypes: antiddosProtectionTagAttrTypes()}, []attr.Value{tagValue})
	if listDiags.HasError() {
		t.Fatalf("failed to build tags list: %v", listDiags.Errors())
	}

	return listValue
}

// antiddosProtectionTestItem builds the DescribeProtections response item.
func antiddosProtectionTestItem() *antiddosv20250903.ProtectionInfo {
	return &antiddosv20250903.ProtectionInfo{
		ProtectionId:    antiddosProtectionStr(antiddosProtectionTestId),
		Name:            antiddosProtectionStr(antiddosProtectionTestName),
		ProtectionLevel: antiddosProtectionStr(antiddosProtectionTestLevel),
		Status:          antiddosProtectionStr("protecting"),
		Tags: []*antiddosv20250903.TagInfo{
			{
				TagKey:   antiddosProtectionStr(antiddosProtectionTestTagKey),
				TagValue: antiddosProtectionStr(antiddosProtectionTestTagValue),
			},
		},
	}
}

// antiddosProtectionTestModel builds the terraform model used for plan/state.
func antiddosProtectionTestModel(t *testing.T, id, name string) svcantiddos.AntiddosProtectionResourceModel {
	t.Helper()

	return svcantiddos.AntiddosProtectionResourceModel{
		Id:              types.StringValue(id),
		Name:            types.StringValue(name),
		ProtectionLevel: types.StringValue(antiddosProtectionTestLevel),
		Tags:            antiddosProtectionTagsValue(t, antiddosProtectionTestTagKey, antiddosProtectionTestTagValue),
	}
}

// assertAntiddosProtectionModel asserts every model field against the cloud
// item returned by antiddosProtectionTestItem.
func assertAntiddosProtectionModel(t *testing.T, m svcantiddos.AntiddosProtectionResourceModel) {
	t.Helper()

	if m.Id.ValueString() != antiddosProtectionTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), antiddosProtectionTestId)
	}
	if m.Name.ValueString() != antiddosProtectionTestName {
		t.Errorf("name = %q, want %q", m.Name.ValueString(), antiddosProtectionTestName)
	}
	if m.ProtectionLevel.ValueString() != antiddosProtectionTestLevel {
		t.Errorf("protection_level = %q, want %q", m.ProtectionLevel.ValueString(), antiddosProtectionTestLevel)
	}

	var tags []svcantiddos.AntiddosProtectionTagModel
	if diags := m.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 {
		t.Fatalf("tags has %d element(s), want 1", len(tags))
	}
	if tags[0].TagKey.ValueString() != antiddosProtectionTestTagKey || tags[0].TagValue.ValueString() != antiddosProtectionTestTagValue {
		t.Errorf("tags = [%+v], want tag_key %q tag_value %q", tags, antiddosProtectionTestTagKey, antiddosProtectionTestTagValue)
	}
}

// antiddosProtectionTestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
type antiddosProtectionTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAntiddosProtectionTestContext(t *testing.T) *antiddosProtectionTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcantiddos.NewAntiddosProtectionResource()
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

	return &antiddosProtectionTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *antiddosProtectionTestContext) plan(t *testing.T, m svcantiddos.AntiddosProtectionResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *antiddosProtectionTestContext) state(t *testing.T, m svcantiddos.AntiddosProtectionResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchAntiddosProtectionSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchAntiddosProtectionSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *antiddosv20250903.Client {
	antiddosClient := &antiddosv20250903.Client{}
	patches.ApplyMethodReturn(client, "UseAntiddosV20250903Client", antiddosClient)

	return antiddosClient
}

// stubAntiddosProtectionDescribe stubs DescribeProtections with the given
// items and records the protection id filter it received.
func stubAntiddosProtectionDescribe(patches *gomonkey.Patches, antiddosClient *antiddosv20250903.Client, items []*antiddosv20250903.ProtectionInfo, gotFilterId *string) {
	patches.ApplyMethodFunc(antiddosClient, "DescribeProtections",
		func(request *antiddosv20250903.DescribeProtectionsRequest) (*antiddosv20250903.DescribeProtectionsResponse, error) {
			if len(request.Filters) != 1 || request.Filters[0] == nil ||
				request.Filters[0].Name == nil || *request.Filters[0].Name != "ProtectionId" ||
				len(request.Filters[0].Values) != 1 || request.Filters[0].Values[0] == nil {
				return nil, fmt.Errorf("expected a ProtectionId filter with exactly one value")
			}

			if gotFilterId != nil {
				*gotFilterId = *request.Filters[0].Values[0]
			}

			return &antiddosv20250903.DescribeProtectionsResponse{Response: &antiddosv20250903.DescribeProtectionsResponseParams{
				Protections: items,
				RequestId:   antiddosProtectionStr("fake-request-id"),
			}}, nil
		})
}

// TestAntiddosProtectionCreateSuccess verifies that Create sends all request
// fields, tracks the returned protection id and refreshes the state.
func TestAntiddosProtectionCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)

	var captured *antiddosv20250903.CreateProtectionRequest
	patches.ApplyMethodFunc(antiddosClient, "CreateProtection",
		func(request *antiddosv20250903.CreateProtectionRequest) (*antiddosv20250903.CreateProtectionResponse, error) {
			captured = request

			return &antiddosv20250903.CreateProtectionResponse{Response: &antiddosv20250903.CreateProtectionResponseParams{
				ProtectionId: antiddosProtectionStr(antiddosProtectionTestId),
				RequestId:    antiddosProtectionStr("fake-request-id"),
			}}, nil
		})

	var gotFilterId string
	stubAntiddosProtectionDescribe(patches, antiddosClient, []*antiddosv20250903.ProtectionInfo{antiddosProtectionTestItem()}, &gotFilterId)

	model := antiddosProtectionTestModel(t, "", antiddosProtectionTestName)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateProtection request is nil")
	}
	if captured.Name == nil || *captured.Name != antiddosProtectionTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, antiddosProtectionTestName)
	}
	if captured.ProtectionLevel == nil || *captured.ProtectionLevel != antiddosProtectionTestLevel {
		t.Errorf("create request protection_level = %v, want %q", captured.ProtectionLevel, antiddosProtectionTestLevel)
	}
	if len(captured.Tags) != 1 || captured.Tags[0] == nil ||
		captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != antiddosProtectionTestTagKey ||
		captured.Tags[0].TagValue == nil || *captured.Tags[0].TagValue != antiddosProtectionTestTagValue {
		t.Errorf("create request tags = %v, want tag_key %q tag_value %q", captured.Tags, antiddosProtectionTestTagKey, antiddosProtectionTestTagValue)
	}
	if gotFilterId != antiddosProtectionTestId {
		t.Errorf("DescribeProtections filter value = %q, want %q", gotFilterId, antiddosProtectionTestId)
	}

	var got svcantiddos.AntiddosProtectionResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAntiddosProtectionModel(t, got)
}

// TestAntiddosProtectionCreateEmptyId verifies that Create fails loudly when
// the API returns no protection id.
func TestAntiddosProtectionCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(antiddosClient, "CreateProtection",
		func(request *antiddosv20250903.CreateProtectionRequest) (*antiddosv20250903.CreateProtectionResponse, error) {
			return &antiddosv20250903.CreateProtectionResponse{Response: &antiddosv20250903.CreateProtectionResponseParams{
				RequestId: antiddosProtectionStr("fake-request-id"),
			}}, nil
		})

	model := antiddosProtectionTestModel(t, "", antiddosProtectionTestName)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty protection id")
	}
}

// TestAntiddosProtectionCreateApiError verifies API failures surface as errors.
func TestAntiddosProtectionCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(antiddosClient, "CreateProtection",
		func(request *antiddosv20250903.CreateProtectionRequest) (*antiddosv20250903.CreateProtectionResponse, error) {
			return nil, fmt.Errorf("create failed")
		})

	model := antiddosProtectionTestModel(t, "", antiddosProtectionTestName)
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAntiddosProtectionReadSuccess verifies Read refreshes all leaf fields.
func TestAntiddosProtectionReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)

	var gotFilterId string
	stubAntiddosProtectionDescribe(patches, antiddosClient, []*antiddosv20250903.ProtectionInfo{antiddosProtectionTestItem()}, &gotFilterId)

	model := antiddosProtectionTestModel(t, antiddosProtectionTestId, antiddosProtectionTestName)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotFilterId != antiddosProtectionTestId {
		t.Errorf("DescribeProtections filter value = %q, want %q", gotFilterId, antiddosProtectionTestId)
	}

	var got svcantiddos.AntiddosProtectionResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAntiddosProtectionModel(t, got)
}

// TestAntiddosProtectionReadBackfillsProtectionLevel verifies that Read records
// the cloud protection_level even when the state does not carry one, which is
// the state right after `terraform import`. Without the backfill the imported
// state holds null, and `protection_level` being Optional+RequiresReplace would
// make the next plan replace the live instance.
func TestAntiddosProtectionReadBackfillsProtectionLevel(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)
	stubAntiddosProtectionDescribe(patches, antiddosClient, []*antiddosv20250903.ProtectionInfo{antiddosProtectionTestItem()}, nil)

	// Import shape: only the id is known, every other attribute is null.
	model := svcantiddos.AntiddosProtectionResourceModel{
		Id:              types.StringValue(antiddosProtectionTestId),
		Name:            types.StringNull(),
		ProtectionLevel: types.StringNull(),
		Tags:            types.ListNull(types.ObjectType{AttrTypes: antiddosProtectionTagAttrTypes()}),
	}

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcantiddos.AntiddosProtectionResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ProtectionLevel.ValueString() != antiddosProtectionTestLevel {
		t.Errorf("protection_level = %q, want the cloud value %q", got.ProtectionLevel.ValueString(), antiddosProtectionTestLevel)
	}
	if got.Name.ValueString() != antiddosProtectionTestName {
		t.Errorf("name = %q, want the cloud value %q", got.Name.ValueString(), antiddosProtectionTestName)
	}
}

// TestAntiddosProtectionReadDetectsTagsDrift verifies that a tag change made
// outside Terraform is recorded from the cloud side instead of keeping the
// previous state value.
func TestAntiddosProtectionReadDetectsTagsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)

	drifted := antiddosProtectionTestItem()
	drifted.Tags = []*antiddosv20250903.TagInfo{
		{
			TagKey:   antiddosProtectionStr(antiddosProtectionTestDriftedTagKey),
			TagValue: antiddosProtectionStr(antiddosProtectionTestDriftedTagVal),
		},
	}
	stubAntiddosProtectionDescribe(patches, antiddosClient, []*antiddosv20250903.ProtectionInfo{drifted}, nil)

	model := antiddosProtectionTestModel(t, antiddosProtectionTestId, antiddosProtectionTestName)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcantiddos.AntiddosProtectionResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var tags []svcantiddos.AntiddosProtectionTagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagValue.ValueString() != antiddosProtectionTestDriftedTagVal {
		t.Errorf("tags = %+v, want the cloud value %q", tags, antiddosProtectionTestDriftedTagVal)
	}
}

// TestAntiddosProtectionReadNotFound verifies that a describe list without the
// tracked protection instance drops the resource from state.
func TestAntiddosProtectionReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)
	stubAntiddosProtectionDescribe(patches, antiddosClient, nil, nil)

	model := antiddosProtectionTestModel(t, antiddosProtectionTestId, antiddosProtectionTestName)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the protection instance is confirmed gone")
	}
}

// TestAntiddosProtectionReadApiError verifies API failures surface as errors
// and keep the state intact.
func TestAntiddosProtectionReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(antiddosClient, "DescribeProtections",
		func(request *antiddosv20250903.DescribeProtectionsRequest) (*antiddosv20250903.DescribeProtectionsResponse, error) {
			return nil, fmt.Errorf("describe failed")
		})

	model := antiddosProtectionTestModel(t, antiddosProtectionTestId, antiddosProtectionTestName)
	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on an API error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state should be kept on an API error")
	}
}

// TestAntiddosProtectionUpdateSuccess verifies Update sends the planned name
// and records the POST-update cloud state from the read-back, not the plan.
func TestAntiddosProtectionUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)

	var captured *antiddosv20250903.ModifyProtectionRequest
	patches.ApplyMethodFunc(antiddosClient, "ModifyProtection",
		func(request *antiddosv20250903.ModifyProtectionRequest) (*antiddosv20250903.ModifyProtectionResponse, error) {
			captured = request

			return &antiddosv20250903.ModifyProtectionResponse{Response: &antiddosv20250903.ModifyProtectionResponseParams{
				RequestId: antiddosProtectionStr("fake-request-id"),
			}}, nil
		})

	normalized := antiddosProtectionTestItem()
	normalized.Name = antiddosProtectionStr(antiddosProtectionTestNormalizedName)
	stubAntiddosProtectionDescribe(patches, antiddosClient, []*antiddosv20250903.ProtectionInfo{normalized}, nil)

	plannedModel := antiddosProtectionTestModel(t, antiddosProtectionTestId, antiddosProtectionTestRenamedName)
	stateModel := antiddosProtectionTestModel(t, antiddosProtectionTestId, antiddosProtectionTestName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyProtection request is nil")
	}
	if captured.ProtectionId == nil || *captured.ProtectionId != antiddosProtectionTestId {
		t.Errorf("update request protection_id = %v, want %q", captured.ProtectionId, antiddosProtectionTestId)
	}
	if captured.Name == nil || *captured.Name != antiddosProtectionTestRenamedName {
		t.Errorf("update request name = %v, want the planned %q", captured.Name, antiddosProtectionTestRenamedName)
	}

	var got svcantiddos.AntiddosProtectionResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != antiddosProtectionTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), antiddosProtectionTestId)
	}
	if got.Name.ValueString() != antiddosProtectionTestNormalizedName {
		t.Errorf("name = %q, want the read-back cloud value %q", got.Name.ValueString(), antiddosProtectionTestNormalizedName)
	}
}

// TestAntiddosProtectionUpdateWithoutNameChange verifies that Update calls no
// write API when the name did not change, while still refreshing the state.
func TestAntiddosProtectionUpdateWithoutNameChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(antiddosClient, "ModifyProtection",
		func(request *antiddosv20250903.ModifyProtectionRequest) (*antiddosv20250903.ModifyProtectionResponse, error) {
			modifyCalls++

			return nil, fmt.Errorf("the modify API must not be called")
		})
	stubAntiddosProtectionDescribe(patches, antiddosClient, []*antiddosv20250903.ProtectionInfo{antiddosProtectionTestItem()}, nil)

	model := antiddosProtectionTestModel(t, antiddosProtectionTestId, antiddosProtectionTestName)
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, model)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, model),
			State: ctx.state(t, model),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyProtection was called %d time(s) although the name did not change", modifyCalls)
	}

	var got svcantiddos.AntiddosProtectionResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertAntiddosProtectionModel(t, got)
}

// TestAntiddosProtectionUpdateApiError verifies update failures surface as
// errors.
func TestAntiddosProtectionUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(antiddosClient, "ModifyProtection",
		func(request *antiddosv20250903.ModifyProtectionRequest) (*antiddosv20250903.ModifyProtectionResponse, error) {
			return nil, fmt.Errorf("modify failed")
		})

	plannedModel := antiddosProtectionTestModel(t, antiddosProtectionTestId, antiddosProtectionTestRenamedName)
	stateModel := antiddosProtectionTestModel(t, antiddosProtectionTestId, antiddosProtectionTestName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on an API error")
	}
}

// TestAntiddosProtectionDeleteSuccess verifies Delete sends the tracked id.
func TestAntiddosProtectionDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)

	var captured *antiddosv20250903.DeleteProtectionRequest
	patches.ApplyMethodFunc(antiddosClient, "DeleteProtection",
		func(request *antiddosv20250903.DeleteProtectionRequest) (*antiddosv20250903.DeleteProtectionResponse, error) {
			captured = request

			return &antiddosv20250903.DeleteProtectionResponse{Response: &antiddosv20250903.DeleteProtectionResponseParams{
				RequestId: antiddosProtectionStr("fake-request-id"),
			}}, nil
		})

	model := antiddosProtectionTestModel(t, antiddosProtectionTestId, antiddosProtectionTestName)
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil || captured.ProtectionId == nil || *captured.ProtectionId != antiddosProtectionTestId {
		t.Errorf("delete request protection_id = %v, want %q", captured, antiddosProtectionTestId)
	}
}

// TestAntiddosProtectionDeleteError verifies that delete failures surface as
// errors.
func TestAntiddosProtectionDeleteError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAntiddosProtectionTestContext(t)
	antiddosClient := patchAntiddosProtectionSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(antiddosClient, "DeleteProtection",
		func(request *antiddosv20250903.DeleteProtectionRequest) (*antiddosv20250903.DeleteProtectionResponse, error) {
			return nil, fmt.Errorf("delete failed")
		})

	model := antiddosProtectionTestModel(t, antiddosProtectionTestId, antiddosProtectionTestName)
	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, model)}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestAntiddosProtectionImportState verifies the id-passthrough import support.
func TestAntiddosProtectionImportState(t *testing.T) {
	ctx := newAntiddosProtectionTestContext(t)
	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	importResp.State.Schema = ctx.schema
	importResp.State.Raw = tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil)
	importer.ImportState(context.Background(),
		resource.ImportStateRequest{ID: antiddosProtectionTestId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var id types.String
	if diags := importResp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("failed to read imported id: %v", diags.Errors())
	}
	if id.ValueString() != antiddosProtectionTestId {
		t.Errorf("imported id = %q, want %q", id.ValueString(), antiddosProtectionTestId)
	}
}
