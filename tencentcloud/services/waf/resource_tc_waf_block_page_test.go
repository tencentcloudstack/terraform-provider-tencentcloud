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
	wafBlockPageTestPageId           = "12345"
	wafBlockPageTestName             = "tf-example-block-page"
	wafBlockPageTestContentType      = "text/html"
	wafBlockPageTestHtml             = "<html>forbidden</html>"
	wafBlockPageTestDesc             = "created by terraform"
	wafBlockPageTestDescCloud        = "cloud-normalized-desc"
	wafBlockPageTestStatus           = 403
	wafBlockPageTestHeaderKey        = "X-Block"
	wafBlockPageTestHeaderValue      = "denied"
	wafBlockPageTestHeaderType       = "custom"
	wafBlockPageTestHeaderDriftedKey = "X-Block-Drifted"
	wafBlockPageTestTagKey           = "env"
	wafBlockPageTestTagValue         = "prod"
	wafBlockPageTestTagDriftedValue  = "staging"
)

// wafBlockPageTestStr returns a pointer to the given string.
func wafBlockPageTestStr(v string) *string { return &v }

// wafBlockPageTestUint64 returns a pointer to the given uint64.
func wafBlockPageTestUint64(v uint64) *uint64 { return &v }

// wafBlockPageTestCustomHeaderAttrTypes mirrors the element type of
// `custom_headers`.
func wafBlockPageTestCustomHeaderAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
		"type":  types.StringType,
	}
}

// wafBlockPageTestTagAttrTypes mirrors the element type of `tags`.
func wafBlockPageTestTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// wafBlockPageTestHeaders builds one custom_headers set element.
func wafBlockPageTestHeaders(key string) types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: wafBlockPageTestCustomHeaderAttrTypes()}, []attr.Value{
		types.ObjectValueMust(wafBlockPageTestCustomHeaderAttrTypes(), map[string]attr.Value{
			"key":   types.StringValue(key),
			"value": types.StringValue(wafBlockPageTestHeaderValue),
			"type":  types.StringValue(wafBlockPageTestHeaderType),
		}),
	})
}

// wafBlockPageTestTags builds one tags set element.
func wafBlockPageTestTags(value string) types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: wafBlockPageTestTagAttrTypes()}, []attr.Value{
		types.ObjectValueMust(wafBlockPageTestTagAttrTypes(), map[string]attr.Value{
			"tag_key":   types.StringValue(wafBlockPageTestTagKey),
			"tag_value": types.StringValue(value),
		}),
	})
}

// wafBlockPageTestItem builds the DescribeCustomPage response item.
func wafBlockPageTestItem() *wafv20180125.CustomPageItem {
	return &wafv20180125.CustomPageItem{
		ID:          wafBlockPageTestStr(wafBlockPageTestPageId),
		Name:        wafBlockPageTestStr(wafBlockPageTestName),
		Status:      wafBlockPageTestUint64(uint64(wafBlockPageTestStatus)),
		ContentType: wafBlockPageTestStr(wafBlockPageTestContentType),
		Html:        wafBlockPageTestStr(wafBlockPageTestHtml),
		Description: wafBlockPageTestStr(wafBlockPageTestDesc),
		CustomHeaders: []*wafv20180125.CustomHeader{
			{
				Key:   wafBlockPageTestStr(wafBlockPageTestHeaderKey),
				Value: wafBlockPageTestStr(wafBlockPageTestHeaderValue),
				Type:  wafBlockPageTestStr(wafBlockPageTestHeaderType),
			},
		},
		TagInfos: []*wafv20180125.TagInfo{
			{
				TagKey:   wafBlockPageTestStr(wafBlockPageTestTagKey),
				TagValue: wafBlockPageTestStr(wafBlockPageTestTagValue),
			},
		},
	}
}

// wafBlockPageTestModel builds the terraform model used for plan/state. Every
// unset attribute carries an explicit typed null value.
func wafBlockPageTestModel() svwaf.WafBlockPageResourceModel {
	return svwaf.WafBlockPageResourceModel{
		Id:            types.StringValue(wafBlockPageTestPageId),
		PageId:        types.StringNull(),
		Name:          types.StringValue(wafBlockPageTestName),
		Status:        types.Int64Value(int64(wafBlockPageTestStatus)),
		ContentType:   types.StringValue(wafBlockPageTestContentType),
		Html:          types.StringValue(wafBlockPageTestHtml),
		CustomHeaders: wafBlockPageTestHeaders(wafBlockPageTestHeaderKey),
		Desc:          types.StringValue(wafBlockPageTestDesc),
		Tags:          wafBlockPageTestTags(wafBlockPageTestTagValue),
	}
}

// wafBlockPageTestContext wires the resource to a configured client; the SDK
// client methods are stubbed per test case.
type wafBlockPageTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newWafBlockPageTestContext(t *testing.T) *wafBlockPageTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svwaf.NewWafBlockPageResource()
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

	return &wafBlockPageTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *wafBlockPageTestContext) plan(t *testing.T, m svwaf.WafBlockPageResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *wafBlockPageTestContext) state(t *testing.T, m svwaf.WafBlockPageResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchWafBlockPageSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchWafBlockPageSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *wafv20180125.Client {
	wafClient := &wafv20180125.Client{}
	patches.ApplyMethodReturn(client, "UseWafV20180125Client", wafClient)

	return wafClient
}

// TestWafBlockPageMetadata verifies the registered type name.
func TestWafBlockPageMetadata(t *testing.T) {
	r := svwaf.NewWafBlockPageResource()

	var resp resource.MetadataResponse
	r.Metadata(context.Background(), resource.MetadataRequest{}, &resp)

	if resp.TypeName != "tencentcloud_waf_block_page" {
		t.Errorf("TypeName = %q, want tencentcloud_waf_block_page", resp.TypeName)
	}
}

// TestWafBlockPageCreateSuccess verifies that Create sends every request field,
// tracks the returned page id and merges the read-back into the state.
func TestWafBlockPageCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafBlockPageTestContext(t)
	wafClient := patchWafBlockPageSdkClient(patches, ctx.client)

	var captured *wafv20180125.AddBlockPageRequest
	patches.ApplyMethodFunc(wafClient, "AddBlockPage", func(req *wafv20180125.AddBlockPageRequest) (*wafv20180125.AddBlockPageResponse, error) {
		captured = req

		return &wafv20180125.AddBlockPageResponse{Response: &wafv20180125.AddBlockPageResponseParams{
			Id:        wafBlockPageTestUint64(12345),
			RequestId: wafBlockPageTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPage", func(req *wafv20180125.DescribeCustomPageRequest) (*wafv20180125.DescribeCustomPageResponse, error) {
		item := wafBlockPageTestItem()
		// The cloud echoes a description that differs from the plan: a KNOWN
		// planned value must still be written back verbatim.
		item.Description = wafBlockPageTestStr(wafBlockPageTestDescCloud)

		return &wafv20180125.DescribeCustomPageResponse{Response: &wafv20180125.DescribeCustomPageResponseParams{
			Pages:     []*wafv20180125.CustomPageItem{item},
			RequestId: wafBlockPageTestStr("fake-request-id"),
		}}, nil
	})

	model := wafBlockPageTestModel()
	model.PageId = types.StringUnknown()

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AddBlockPage request is nil")
	}
	if captured.Name == nil || *captured.Name != wafBlockPageTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, wafBlockPageTestName)
	}
	if captured.Status == nil || *captured.Status != uint64(wafBlockPageTestStatus) {
		t.Errorf("create request status = %v, want %d", captured.Status, wafBlockPageTestStatus)
	}
	if captured.ContentType == nil || *captured.ContentType != wafBlockPageTestContentType {
		t.Errorf("create request content_type = %v, want %q", captured.ContentType, wafBlockPageTestContentType)
	}
	if captured.Html == nil || *captured.Html != wafBlockPageTestHtml {
		t.Errorf("create request html = %v, want %q", captured.Html, wafBlockPageTestHtml)
	}
	if captured.Desc == nil || *captured.Desc != wafBlockPageTestDesc {
		t.Errorf("create request desc = %v, want %q", captured.Desc, wafBlockPageTestDesc)
	}
	if len(captured.CustomHeaders) != 1 || captured.CustomHeaders[0] == nil ||
		captured.CustomHeaders[0].Key == nil || *captured.CustomHeaders[0].Key != wafBlockPageTestHeaderKey {
		t.Errorf("create request custom_headers = %v, want key %q", captured.CustomHeaders, wafBlockPageTestHeaderKey)
	}
	if len(captured.Tags) != 1 || captured.Tags[0] == nil ||
		captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != wafBlockPageTestTagKey {
		t.Errorf("create request tags = %v, want key %q", captured.Tags, wafBlockPageTestTagKey)
	}

	var got svwaf.WafBlockPageResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != wafBlockPageTestPageId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), wafBlockPageTestPageId)
	}
	if got.PageId.ValueString() != wafBlockPageTestPageId {
		t.Errorf("page_id = %q, want %q", got.PageId.ValueString(), wafBlockPageTestPageId)
	}
	// The known planned values stay verbatim (never adopt the diverging cloud value).
	if got.Desc.ValueString() != wafBlockPageTestDesc {
		t.Errorf("desc = %q, want the planned %q (never the diverging cloud value)", got.Desc.ValueString(), wafBlockPageTestDesc)
	}
	if got.Name.ValueString() != wafBlockPageTestName {
		t.Errorf("name = %q, want the planned %q", got.Name.ValueString(), wafBlockPageTestName)
	}
	if !got.CustomHeaders.Equal(model.CustomHeaders) {
		t.Errorf("custom_headers = %v, want the planned value", got.CustomHeaders)
	}
	if !got.Tags.Equal(model.Tags) {
		t.Errorf("tags = %v, want the planned value", got.Tags)
	}
}

// TestWafBlockPageCreateOmittedOptionals verifies that an apply which omitted
// every Optional+Computed attribute adopts the cloud answer for all of them and
// sends none of them.
func TestWafBlockPageCreateOmittedOptionals(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafBlockPageTestContext(t)
	wafClient := patchWafBlockPageSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(wafClient, "AddBlockPage", func(req *wafv20180125.AddBlockPageRequest) (*wafv20180125.AddBlockPageResponse, error) {
		if req.Desc != nil || req.CustomHeaders != nil || req.Tags != nil {
			t.Errorf("omitted attributes must not be sent: %+v", req)
		}

		return &wafv20180125.AddBlockPageResponse{Response: &wafv20180125.AddBlockPageResponseParams{
			Id:        wafBlockPageTestUint64(12345),
			RequestId: wafBlockPageTestStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPage", func(req *wafv20180125.DescribeCustomPageRequest) (*wafv20180125.DescribeCustomPageResponse, error) {
		return &wafv20180125.DescribeCustomPageResponse{Response: &wafv20180125.DescribeCustomPageResponseParams{
			Pages:     []*wafv20180125.CustomPageItem{wafBlockPageTestItem()},
			RequestId: wafBlockPageTestStr("fake-request-id"),
		}}, nil
	})

	model := wafBlockPageTestModel()
	model.PageId = types.StringUnknown()
	model.Desc = types.StringUnknown()
	model.CustomHeaders = types.SetUnknown(types.ObjectType{AttrTypes: wafBlockPageTestCustomHeaderAttrTypes()})
	model.Tags = types.SetUnknown(types.ObjectType{AttrTypes: wafBlockPageTestTagAttrTypes()})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svwaf.WafBlockPageResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Desc.ValueString() != wafBlockPageTestDesc {
		t.Errorf("desc = %q, want the read-back value %q", got.Desc.ValueString(), wafBlockPageTestDesc)
	}
	if got.CustomHeaders.IsUnknown() || got.CustomHeaders.IsNull() || len(got.CustomHeaders.Elements()) != 1 {
		t.Errorf("custom_headers = %v, want the single read-back header", got.CustomHeaders)
	}
	if got.Tags.IsUnknown() || got.Tags.IsNull() || len(got.Tags.Elements()) != 1 {
		t.Errorf("tags = %v, want the single read-back tag", got.Tags)
	}
}

// TestWafBlockPageCreateEmptyId verifies that Create fails loudly when the API
// returns no page id.
func TestWafBlockPageCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafBlockPageTestContext(t)
	wafClient := patchWafBlockPageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "AddBlockPage", func(req *wafv20180125.AddBlockPageRequest) (*wafv20180125.AddBlockPageResponse, error) {
		return &wafv20180125.AddBlockPageResponse{Response: &wafv20180125.AddBlockPageResponseParams{
			RequestId: wafBlockPageTestStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, wafBlockPageTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, wafBlockPageTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty page id")
	}
}

// TestWafBlockPageCreateApiError verifies API failures surface as errors.
func TestWafBlockPageCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafBlockPageTestContext(t)
	wafClient := patchWafBlockPageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "AddBlockPage", func(req *wafv20180125.AddBlockPageRequest) (*wafv20180125.AddBlockPageResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, wafBlockPageTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, wafBlockPageTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestWafBlockPageReadSuccess verifies Read refreshes all leaf fields.
func TestWafBlockPageReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafBlockPageTestContext(t)
	wafClient := patchWafBlockPageSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(wafClient, "DescribeCustomPage", func(req *wafv20180125.DescribeCustomPageRequest) (*wafv20180125.DescribeCustomPageResponse, error) {
		return &wafv20180125.DescribeCustomPageResponse{Response: &wafv20180125.DescribeCustomPageResponseParams{
			Pages:     []*wafv20180125.CustomPageItem{wafBlockPageTestItem()},
			RequestId: wafBlockPageTestStr("fake-request-id"),
		}}, nil
	})

	model := wafBlockPageTestModel()
	model.PageId = types.StringValue(wafBlockPageTestPageId)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svwaf.WafBlockPageResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != wafBlockPageTestPageId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), wafBlockPageTestPageId)
	}
	if got.PageId.ValueString() != wafBlockPageTestPageId {
		t.Errorf("page_id = %q, want %q", got.PageId.ValueString(), wafBlockPageTestPageId)
	}
	if got.Name.ValueString() != wafBlockPageTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), wafBlockPageTestName)
	}
	if got.Status.ValueInt64() != int64(wafBlockPageTestStatus) {
		t.Errorf("status = %d, want %d", got.Status.ValueInt64(), wafBlockPageTestStatus)
	}
	if got.Desc.ValueString() != wafBlockPageTestDesc {
		t.Errorf("desc = %q, want %q", got.Desc.ValueString(), wafBlockPageTestDesc)
	}
}

// TestWafBlockPageReadDetectsDrift verifies a user-configurable field is
// refreshed from the cloud: the state holds the original values, the cloud now
// answers different ones, and Read must record the cloud values so out-of-band
// changes show up in the next plan.
func TestWafBlockPageReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafBlockPageTestContext(t)
	wafClient := patchWafBlockPageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPage", func(req *wafv20180125.DescribeCustomPageRequest) (*wafv20180125.DescribeCustomPageResponse, error) {
		drifted := wafBlockPageTestItem()
		drifted.Name = wafBlockPageTestStr("tf-example-block-page-drifted")
		drifted.Description = wafBlockPageTestStr(wafBlockPageTestDescCloud)
		drifted.CustomHeaders = []*wafv20180125.CustomHeader{
			{
				Key:   wafBlockPageTestStr(wafBlockPageTestHeaderDriftedKey),
				Value: wafBlockPageTestStr(wafBlockPageTestHeaderValue),
				Type:  wafBlockPageTestStr(wafBlockPageTestHeaderType),
			},
		}
		drifted.TagInfos = []*wafv20180125.TagInfo{
			{
				TagKey:   wafBlockPageTestStr(wafBlockPageTestTagKey),
				TagValue: wafBlockPageTestStr(wafBlockPageTestTagDriftedValue),
			},
		}

		return &wafv20180125.DescribeCustomPageResponse{Response: &wafv20180125.DescribeCustomPageResponseParams{
			Pages:     []*wafv20180125.CustomPageItem{drifted},
			RequestId: wafBlockPageTestStr("fake-request-id"),
		}}, nil
	})

	model := wafBlockPageTestModel()
	model.PageId = types.StringValue(wafBlockPageTestPageId)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, model)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, model)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svwaf.WafBlockPageResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != "tf-example-block-page-drifted" {
		t.Errorf("name = %q, want the cloud value", got.Name.ValueString())
	}
	if got.Desc.ValueString() != wafBlockPageTestDescCloud {
		t.Errorf("desc = %q, want the cloud value %q", got.Desc.ValueString(), wafBlockPageTestDescCloud)
	}
	var headers []svwaf.WafBlockPageCustomHeaderModel
	if diags := got.CustomHeaders.ElementsAs(context.Background(), &headers, false); diags.HasError() {
		t.Fatalf("custom_headers: %v", diags.Errors())
	}
	if len(headers) != 1 || headers[0].Key.ValueString() != wafBlockPageTestHeaderDriftedKey {
		t.Errorf("custom_headers = %v, want the cloud value %q", headers, wafBlockPageTestHeaderDriftedKey)
	}
	var tags []svwaf.WafBlockPageTagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagValue.ValueString() != wafBlockPageTestTagDriftedValue {
		t.Errorf("tags = %v, want the cloud value %q", tags, wafBlockPageTestTagDriftedValue)
	}
}

// TestWafBlockPageReadNotFound verifies that a describe list without the
// tracked page drops the resource from state (confirmed not-found).
func TestWafBlockPageReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafBlockPageTestContext(t)
	wafClient := patchWafBlockPageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPage", func(req *wafv20180125.DescribeCustomPageRequest) (*wafv20180125.DescribeCustomPageResponse, error) {
		return &wafv20180125.DescribeCustomPageResponse{Response: &wafv20180125.DescribeCustomPageResponseParams{
			Pages:     []*wafv20180125.CustomPageItem{},
			RequestId: wafBlockPageTestStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, wafBlockPageTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, wafBlockPageTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the block page is confirmed gone")
	}
}

// TestWafBlockPageReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
func TestWafBlockPageReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafBlockPageTestContext(t)
	wafClient := patchWafBlockPageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "DescribeCustomPage", func(req *wafv20180125.DescribeCustomPageRequest) (*wafv20180125.DescribeCustomPageResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, wafBlockPageTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, wafBlockPageTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestWafBlockPageUpdateNoop verifies that Update persists the plan unchanged
// and calls no cloud API (every configurable attribute is RequiresReplace).
func TestWafBlockPageUpdateNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafBlockPageTestContext(t)
	wafClient := patchWafBlockPageSdkClient(patches, ctx.client)

	addCalls := 0
	patches.ApplyMethodFunc(wafClient, "AddBlockPage", func(req *wafv20180125.AddBlockPageRequest) (*wafv20180125.AddBlockPageResponse, error) {
		addCalls++

		return nil, fmt.Errorf("the create API must not be called by Update")
	})

	plannedModel := wafBlockPageTestModel()
	plannedModel.Desc = types.StringValue(wafBlockPageTestDescCloud)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, wafBlockPageTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, wafBlockPageTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if addCalls != 0 {
		t.Errorf("AddBlockPage was called %d time(s) for a no-op update", addCalls)
	}

	var got svwaf.WafBlockPageResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Desc.ValueString() != wafBlockPageTestDescCloud {
		t.Errorf("desc = %q, want the planned %q", got.Desc.ValueString(), wafBlockPageTestDescCloud)
	}
}

// TestWafBlockPageDeleteSuccess verifies Delete sends the delete request with
// the tracked page id.
func TestWafBlockPageDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafBlockPageTestContext(t)
	wafClient := patchWafBlockPageSdkClient(patches, ctx.client)

	var captured *wafv20180125.DeleteBlockPageRequest
	patches.ApplyMethodFunc(wafClient, "DeleteBlockPage", func(req *wafv20180125.DeleteBlockPageRequest) (*wafv20180125.DeleteBlockPageResponse, error) {
		captured = req

		return &wafv20180125.DeleteBlockPageResponse{Response: &wafv20180125.DeleteBlockPageResponseParams{
			RequestId: wafBlockPageTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, wafBlockPageTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteBlockPage request is nil")
	}
	if captured.Id == nil || *captured.Id != 12345 {
		t.Errorf("delete request id = %v, want 12345", captured.Id)
	}
}

// TestWafBlockPageDeleteApiError verifies API failures surface as errors.
func TestWafBlockPageDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newWafBlockPageTestContext(t)
	wafClient := patchWafBlockPageSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(wafClient, "DeleteBlockPage", func(req *wafv20180125.DeleteBlockPageRequest) (*wafv20180125.DeleteBlockPageResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, wafBlockPageTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
