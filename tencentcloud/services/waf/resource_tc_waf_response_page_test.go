package waf_test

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

	wafv20180125 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/waf/v20180125"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svwaf "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/waf"
)

const (
	wafResponsePageTestId          = "12345"
	wafResponsePageTestNumericId   = uint64(12345)
	wafResponsePageTestName        = "tf-example-response-page"
	wafResponsePageTestContentType = "text/html"
	wafResponsePageTestHtml        = "<html>blocked</html>"
	wafResponsePageTestDesc        = "created by terraform"
	wafResponsePageTestStatus      = int64(500)
)

func wafResponsePageStr(v string) *string { return &v }

func wafResponsePageUint64(v uint64) *uint64 { return &v }

// wafResponsePageTestItem builds the DescribeCustomPage response item.
func wafResponsePageTestItem() *wafv20180125.CustomPageItem {
	return &wafv20180125.CustomPageItem{
		ID:          wafResponsePageStr(wafResponsePageTestId),
		Name:        wafResponsePageStr(wafResponsePageTestName),
		Status:      wafResponsePageUint64(uint64(wafResponsePageTestStatus)),
		ContentType: wafResponsePageStr(wafResponsePageTestContentType),
		Html:        wafResponsePageStr(wafResponsePageTestHtml),
		Description: wafResponsePageStr(wafResponsePageTestDesc),
		CustomHeaders: []*wafv20180125.CustomHeader{
			{
				Key:   wafResponsePageStr("X-Custom-Header"),
				Value: wafResponsePageStr("custom"),
				Type:  wafResponsePageStr("custom"),
			},
		},
		TagInfos: []*wafv20180125.TagInfo{
			{
				TagKey:   wafResponsePageStr("env"),
				TagValue: wafResponsePageStr("test"),
			},
		},
	}
}

func wafResponsePageTestCustomHeaders() types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: wafResponsePageCustomHeaderAttrTypes()}, []attr.Value{
		types.ObjectValueMust(wafResponsePageCustomHeaderAttrTypes(), map[string]attr.Value{
			"key":   types.StringValue("X-Custom-Header"),
			"value": types.StringValue("custom"),
			"type":  types.StringValue("custom"),
		}),
	})
}

func wafResponsePageTestTags() types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: wafResponsePageTagAttrTypes()}, []attr.Value{
		types.ObjectValueMust(wafResponsePageTagAttrTypes(), map[string]attr.Value{
			"tag_key":   types.StringValue("env"),
			"tag_value": types.StringValue("test"),
		}),
	})
}

func wafResponsePageCustomHeaderAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
		"type":  types.StringType,
	}
}

func wafResponsePageTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// wafResponsePageTestModel builds the terraform model used for plan/state.
// Every attribute carries an explicit typed value or null.
func wafResponsePageTestModel() svwaf.WafResponsePageResourceModel {
	return svwaf.WafResponsePageResourceModel{
		Id:            types.StringValue(wafResponsePageTestId),
		PageId:        types.Int64Value(int64(wafResponsePageTestNumericId)),
		Name:          types.StringValue(wafResponsePageTestName),
		Status:        types.Int64Value(wafResponsePageTestStatus),
		ContentType:   types.StringValue(wafResponsePageTestContentType),
		Html:          types.StringValue(wafResponsePageTestHtml),
		CustomHeaders: wafResponsePageTestCustomHeaders(),
		Desc:          types.StringValue(wafResponsePageTestDesc),
		Tags:          wafResponsePageTestTags(),
	}
}

// wafResponsePageTestUnknownComputed marks the cloud-owned Computed identifiers
// that the framework plans as unknown on create.
func wafResponsePageTestUnknownComputed(m svwaf.WafResponsePageResourceModel) svwaf.WafResponsePageResourceModel {
	m.Id = types.StringUnknown()
	m.PageId = types.Int64Unknown()

	return m
}

// assertWafResponsePageModel asserts the identity and the read-back fields.
func assertWafResponsePageModel(t *testing.T, m svwaf.WafResponsePageResourceModel) {
	t.Helper()

	if m.Id.ValueString() != wafResponsePageTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), wafResponsePageTestId)
	}
	if m.PageId.ValueInt64() != int64(wafResponsePageTestNumericId) {
		t.Errorf("page_id = %d, want %d", m.PageId.ValueInt64(), wafResponsePageTestNumericId)
	}
	if m.Name.ValueString() != wafResponsePageTestName {
		t.Errorf("name = %q, want %q", m.Name.ValueString(), wafResponsePageTestName)
	}
	if m.Status.ValueInt64() != wafResponsePageTestStatus {
		t.Errorf("status = %d, want %d", m.Status.ValueInt64(), wafResponsePageTestStatus)
	}
	if m.ContentType.ValueString() != wafResponsePageTestContentType {
		t.Errorf("content_type = %q, want %q", m.ContentType.ValueString(), wafResponsePageTestContentType)
	}
	if m.Html.ValueString() != wafResponsePageTestHtml {
		t.Errorf("html = %q, want %q", m.Html.ValueString(), wafResponsePageTestHtml)
	}
	if m.Desc.ValueString() != wafResponsePageTestDesc {
		t.Errorf("desc = %q, want %q", m.Desc.ValueString(), wafResponsePageTestDesc)
	}
}

// wafResponsePageTestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type wafResponsePageTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newWafResponsePageTestContext(t *testing.T) *wafResponsePageTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svwaf.NewWafResponsePageResource()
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

	return &wafResponsePageTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *wafResponsePageTestContext) plan(t *testing.T, m svwaf.WafResponsePageResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *wafResponsePageTestContext) state(t *testing.T, m svwaf.WafResponsePageResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchWafResponsePageSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchWafResponsePageSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *wafv20180125.Client {
	wafClient := &wafv20180125.Client{}
	patches.ApplyMethodReturn(client, "UseWafV20180125Client", wafClient)

	return wafClient
}

// TestWafResponsePageCreateSuccess verifies that Create sends all request
// fields, tracks the returned page id and refreshes the state.
func TestWafResponsePageCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafResponsePageTestContext(t)
	wafClient := patchWafResponsePageSdkClient(patches, ctx.client)

	var captured *wafv20180125.AddResponsePageRequest
	patches.ApplyMethodFunc(wafClient, "AddResponsePage", func(req *wafv20180125.AddResponsePageRequest) (*wafv20180125.AddResponsePageResponse, error) {
		captured = req

		return &wafv20180125.AddResponsePageResponse{Response: &wafv20180125.AddResponsePageResponseParams{
			Id:        wafResponsePageUint64(wafResponsePageTestNumericId),
			RequestId: wafResponsePageStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPage", func(req *wafv20180125.DescribeCustomPageRequest) (*wafv20180125.DescribeCustomPageResponse, error) {
		return &wafv20180125.DescribeCustomPageResponse{Response: &wafv20180125.DescribeCustomPageResponseParams{
			Pages:     []*wafv20180125.CustomPageItem{wafResponsePageTestItem()},
			RequestId: wafResponsePageStr("fake-request-id"),
		}}, nil
	})

	model := wafResponsePageTestUnknownComputed(wafResponsePageTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AddResponsePage request is nil")
	}
	if captured.Name == nil || *captured.Name != wafResponsePageTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, wafResponsePageTestName)
	}
	if captured.Status == nil || *captured.Status != uint64(wafResponsePageTestStatus) {
		t.Errorf("create request status = %v, want %d", captured.Status, wafResponsePageTestStatus)
	}
	if captured.ContentType == nil || *captured.ContentType != wafResponsePageTestContentType {
		t.Errorf("create request content_type = %v, want %q", captured.ContentType, wafResponsePageTestContentType)
	}
	if captured.Html == nil || *captured.Html != wafResponsePageTestHtml {
		t.Errorf("create request html = %v, want %q", captured.Html, wafResponsePageTestHtml)
	}
	if captured.Desc == nil || *captured.Desc != wafResponsePageTestDesc {
		t.Errorf("create request desc = %v, want %q", captured.Desc, wafResponsePageTestDesc)
	}
	if len(captured.CustomHeaders) != 1 || captured.CustomHeaders[0] == nil || captured.CustomHeaders[0].Key == nil || *captured.CustomHeaders[0].Key != "X-Custom-Header" {
		t.Errorf("create request custom_headers = %v, want one header with key X-Custom-Header", captured.CustomHeaders)
	}
	if len(captured.Tags) != 1 || captured.Tags[0] == nil || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != "env" {
		t.Errorf("create request tags = %v, want one tag with tag_key env", captured.Tags)
	}
	if captured.Id != nil {
		t.Errorf("create request id = %v, want nil on create", *captured.Id)
	}

	var got svwaf.WafResponsePageResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertWafResponsePageModel(t, got)
}

// TestWafResponsePageCreateEmptyId verifies that Create fails loudly when the
// API returns no page id.
func TestWafResponsePageCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafResponsePageTestContext(t)
	wafClient := patchWafResponsePageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "AddResponsePage", func(req *wafv20180125.AddResponsePageRequest) (*wafv20180125.AddResponsePageResponse, error) {
		return &wafv20180125.AddResponsePageResponse{Response: &wafv20180125.AddResponsePageResponseParams{
			RequestId: wafResponsePageStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, wafResponsePageTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, wafResponsePageTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty page id")
	}
}

// TestWafResponsePageCreateApiError verifies API failures surface as errors.
func TestWafResponsePageCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafResponsePageTestContext(t)
	wafClient := patchWafResponsePageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "AddResponsePage", func(req *wafv20180125.AddResponsePageRequest) (*wafv20180125.AddResponsePageResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, wafResponsePageTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, wafResponsePageTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestWafResponsePageReadSuccess verifies Read refreshes all fields.
func TestWafResponsePageReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafResponsePageTestContext(t)
	wafClient := patchWafResponsePageSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(wafClient, "DescribeCustomPage", func(req *wafv20180125.DescribeCustomPageRequest) (*wafv20180125.DescribeCustomPageResponse, error) {
		return &wafv20180125.DescribeCustomPageResponse{Response: &wafv20180125.DescribeCustomPageResponseParams{
			Pages:     []*wafv20180125.CustomPageItem{wafResponsePageTestItem()},
			RequestId: wafResponsePageStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, wafResponsePageTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, wafResponsePageTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svwaf.WafResponsePageResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertWafResponsePageModel(t, got)
}

// TestWafResponsePageReadNotFound verifies that a describe list without the
// tracked page drops the resource from state (confirmed not-found).
func TestWafResponsePageReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafResponsePageTestContext(t)
	wafClient := patchWafResponsePageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPage", func(req *wafv20180125.DescribeCustomPageRequest) (*wafv20180125.DescribeCustomPageResponse, error) {
		return &wafv20180125.DescribeCustomPageResponse{Response: &wafv20180125.DescribeCustomPageResponseParams{
			RequestId: wafResponsePageStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, wafResponsePageTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, wafResponsePageTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the response page is confirmed gone")
	}
}

// TestWafResponsePageReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
func TestWafResponsePageReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafResponsePageTestContext(t)
	wafClient := patchWafResponsePageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPage", func(req *wafv20180125.DescribeCustomPageRequest) (*wafv20180125.DescribeCustomPageResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, wafResponsePageTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, wafResponsePageTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestWafResponsePageReadDetectsDrift verifies Read records the cloud truth:
// the state holds the original name, the cloud now answers a different name,
// and Read must write the cloud value back so the drift shows in the next plan.
func TestWafResponsePageReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafResponsePageTestContext(t)
	wafClient := patchWafResponsePageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPage", func(req *wafv20180125.DescribeCustomPageRequest) (*wafv20180125.DescribeCustomPageResponse, error) {
		drifted := wafResponsePageTestItem()
		drifted.Name = wafResponsePageStr("cloud-renamed-page")
		drifted.Description = wafResponsePageStr("cloud-updated-desc")

		return &wafv20180125.DescribeCustomPageResponse{Response: &wafv20180125.DescribeCustomPageResponseParams{
			Pages:     []*wafv20180125.CustomPageItem{drifted},
			RequestId: wafResponsePageStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, wafResponsePageTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, wafResponsePageTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svwaf.WafResponsePageResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != "cloud-renamed-page" {
		t.Errorf("name = %q, want the cloud value %q", got.Name.ValueString(), "cloud-renamed-page")
	}
	if got.Desc.ValueString() != "cloud-updated-desc" {
		t.Errorf("desc = %q, want the cloud value %q", got.Desc.ValueString(), "cloud-updated-desc")
	}
}

// TestWafResponsePageUpdateNoop verifies Update only persists the plan: every
// configurable attribute is RequiresReplace, so no cloud API is called from
// the Update body.
func TestWafResponsePageUpdateNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafResponsePageTestContext(t)
	wafClient := patchWafResponsePageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "AddResponsePage", func(req *wafv20180125.AddResponsePageRequest) (*wafv20180125.AddResponsePageResponse, error) {
		return nil, fmt.Errorf("AddResponsePage must not be called from Update")
	})
	patches.ApplyMethodFunc(wafClient, "DeleteResponsePage", func(req *wafv20180125.DeleteResponsePageRequest) (*wafv20180125.DeleteResponsePageResponse, error) {
		return nil, fmt.Errorf("DeleteResponsePage must not be called from Update")
	})

	plannedModel := wafResponsePageTestModel()
	plannedModel.Desc = types.StringValue("updated description")

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, wafResponsePageTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, wafResponsePageTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svwaf.WafResponsePageResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Desc.ValueString() != "updated description" {
		t.Errorf("desc = %q, want the planned value %q", got.Desc.ValueString(), "updated description")
	}
}

// TestWafResponsePageDeleteSuccess verifies Delete sends the delete request
// with the tracked page id.
func TestWafResponsePageDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafResponsePageTestContext(t)
	wafClient := patchWafResponsePageSdkClient(patches, ctx.client)

	var captured *wafv20180125.DeleteResponsePageRequest
	patches.ApplyMethodFunc(wafClient, "DeleteResponsePage", func(req *wafv20180125.DeleteResponsePageRequest) (*wafv20180125.DeleteResponsePageResponse, error) {
		captured = req

		return &wafv20180125.DeleteResponsePageResponse{Response: &wafv20180125.DeleteResponsePageResponseParams{
			RequestId: wafResponsePageStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, wafResponsePageTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteResponsePage request is nil")
	}
	if captured.Id == nil || *captured.Id != wafResponsePageTestNumericId {
		t.Errorf("delete request id = %v, want %d", captured.Id, wafResponsePageTestNumericId)
	}
}

// TestWafResponsePageDeleteApiError verifies Delete surfaces API failures.
func TestWafResponsePageDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafResponsePageTestContext(t)
	wafClient := patchWafResponsePageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "DeleteResponsePage", func(req *wafv20180125.DeleteResponsePageRequest) (*wafv20180125.DeleteResponsePageResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, wafResponsePageTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
