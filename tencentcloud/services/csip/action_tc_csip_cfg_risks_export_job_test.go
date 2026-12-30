package csip_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcsip "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/csip"
)

const (
	csipCfgRisksExportJobTestTimeout = "5s"
	// The SDK serializes uint64 as a JSON number string, so the fake values
	// use the same string form for assertion round-trips.
	csipCfgRisksExportJobTestStandardId = 3
	csipCfgRisksExportJobTestAssetTagId = 1
)

func csipCfgRisksExportJobStr(v string) *string { return &v }

// csipCfgRisksExportJobTimeoutsType mirrors the `timeouts` block of the
// schema.
func csipCfgRisksExportJobTimeoutsType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{"invoke": tftypes.String}}
}

// csipCfgRisksExportJobFilterType mirrors the `filters` nested block of the
// schema.
func csipCfgRisksExportJobFilterType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"name":        tftypes.String,
		"values":      tftypes.List{ElementType: tftypes.String},
		"exact_match": tftypes.String,
	}}
}

// csipCfgRisksExportJobConfigType mirrors EVERY attribute and block of the
// schema (derive it from the generated schema attribute by attribute).
func csipCfgRisksExportJobConfigType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"member_id":          tftypes.List{ElementType: tftypes.String},
		"filters":            tftypes.List{ElementType: csipCfgRisksExportJobFilterType()},
		"limit":              tftypes.Number,
		"offset":             tftypes.Number,
		"order":              tftypes.String,
		"by":                 tftypes.String,
		"standard_ids":       tftypes.List{ElementType: tftypes.Number},
		"asset_tag_ids":      tftypes.List{ElementType: tftypes.Number},
		"result_output_file": tftypes.String,
		"timeouts":           csipCfgRisksExportJobTimeoutsType(),
	}}
}

func csipCfgRisksExportJobNullValue(t tftypes.Type) tftypes.Value {
	return tftypes.NewValue(t, nil)
}

func csipCfgRisksExportJobStringList(values []string) tftypes.Value {
	if values == nil {
		return csipCfgRisksExportJobNullValue(tftypes.List{ElementType: tftypes.String})
	}
	elements := make([]tftypes.Value, 0, len(values))
	for _, v := range values {
		elements = append(elements, tftypes.NewValue(tftypes.String, v))
	}

	return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, elements)
}

func csipCfgRisksExportJobNumberList(values []int64) tftypes.Value {
	if values == nil {
		return csipCfgRisksExportJobNullValue(tftypes.List{ElementType: tftypes.Number})
	}
	elements := make([]tftypes.Value, 0, len(values))
	for _, v := range values {
		elements = append(elements, tftypes.NewValue(tftypes.Number, v))
	}

	return tftypes.NewValue(tftypes.List{ElementType: tftypes.Number}, elements)
}

// buildCsipCfgRisksExportJobConfig builds the raw config. A nil slice leaves
// the list attribute unset, a nil number/string leaves the scalar unset, a
// nil invoke leaves the timeouts block null.
func buildCsipCfgRisksExportJobConfig(memberIds []string, filters []tftypes.Value, limit, offset *int64, order, by *string, standardIds, assetTagIds []int64, resultOutputFile, invoke *string) tftypes.Value {
	timeouts := csipCfgRisksExportJobNullValue(csipCfgRisksExportJobTimeoutsType())
	if invoke != nil {
		timeouts = tftypes.NewValue(csipCfgRisksExportJobTimeoutsType(), map[string]tftypes.Value{
			"invoke": tftypes.NewValue(tftypes.String, *invoke),
		})
	}

	filtersList := csipCfgRisksExportJobNullValue(tftypes.List{ElementType: csipCfgRisksExportJobFilterType()})
	if filters != nil {
		filtersList = tftypes.NewValue(tftypes.List{ElementType: csipCfgRisksExportJobFilterType()}, filters)
	}

	var limitValue, offsetValue interface{}
	if limit != nil {
		limitValue = *limit
	}
	if offset != nil {
		offsetValue = *offset
	}
	var orderValue, byValue interface{}
	if order != nil {
		orderValue = *order
	}
	if by != nil {
		byValue = *by
	}

	var resultOutputFileValue interface{}
	if resultOutputFile != nil {
		resultOutputFileValue = *resultOutputFile
	}

	return tftypes.NewValue(csipCfgRisksExportJobConfigType(), map[string]tftypes.Value{
		"member_id":          csipCfgRisksExportJobStringList(memberIds),
		"filters":            filtersList,
		"limit":              tftypes.NewValue(tftypes.Number, limitValue),
		"offset":             tftypes.NewValue(tftypes.Number, offsetValue),
		"order":              tftypes.NewValue(tftypes.String, orderValue),
		"by":                 tftypes.NewValue(tftypes.String, byValue),
		"standard_ids":       csipCfgRisksExportJobNumberList(standardIds),
		"asset_tag_ids":      csipCfgRisksExportJobNumberList(assetTagIds),
		"result_output_file": tftypes.NewValue(tftypes.String, resultOutputFileValue),
		"timeouts":           timeouts,
	})
}

// patchCsipCfgRisksExportJobSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCsipCfgRisksExportJobSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *csipv20221121.Client {
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	return csipClient
}

// stubCsipCfgRisksExportJobCreate stubs the CreateCFGRisksExportJob API and
// returns the created fake job id.
func stubCsipCfgRisksExportJobCreate(patches *gomonkey.Patches, csipClient *csipv20221121.Client, jobId string) {
	patches.ApplyMethodFunc(csipClient, "CreateCFGRisksExportJobWithContext", func(_ context.Context, request *csipv20221121.CreateCFGRisksExportJobRequest) (*csipv20221121.CreateCFGRisksExportJobResponse, error) {
		return &csipv20221121.CreateCFGRisksExportJobResponse{Response: &csipv20221121.CreateCFGRisksExportJobResponseParams{
			JobId:     csipCfgRisksExportJobStr(jobId),
			RequestId: csipCfgRisksExportJobStr("fake-request-id"),
		}}, nil
	})
}

// csipCfgRisksExportJobStatusProbe records how the async status API was
// polled.
type csipCfgRisksExportJobStatusProbe struct {
	calls        int
	lastJobId    string
	lastMemberId []*string
}

// stubCsipCfgRisksExportJobStatus stubs the async status API with a fixed
// status and returns a probe. A success case asserts on the probe: without
// that assertion an Invoke that skips the wait entirely would still pass.
func stubCsipCfgRisksExportJobStatus(patches *gomonkey.Patches, csipClient *csipv20221121.Client, status string) *csipCfgRisksExportJobStatusProbe {
	probe := &csipCfgRisksExportJobStatusProbe{}
	patches.ApplyMethodFunc(csipClient, "DescribeExportJobDownloadURL", func(request *csipv20221121.DescribeExportJobDownloadURLRequest) (*csipv20221121.DescribeExportJobDownloadURLResponse, error) {
		probe.calls++
		if request.JobID != nil {
			probe.lastJobId = *request.JobID
		}
		probe.lastMemberId = request.MemberId

		return &csipv20221121.DescribeExportJobDownloadURLResponse{Response: &csipv20221121.DescribeExportJobDownloadURLResponseParams{
			DownloadURL:  csipCfgRisksExportJobStr("https://example.com/export?signature=fake"),
			ExportStatus: csipCfgRisksExportJobStr(status),
			RequestId:    csipCfgRisksExportJobStr("fake-request-id"),
		}}, nil
	})

	return probe
}

// csipCfgRisksExportJobTestContext wires the action to a configured client.
type csipCfgRisksExportJobTestContext struct {
	action action.Action
	schema schema.Schema
	client *connectivity.TencentCloudClient
}

func newCsipCfgRisksExportJobTestContext(t *testing.T) *csipCfgRisksExportJobTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	act := svcsip.NewCsipCfgRisksExportJob()
	configured, ok := act.(action.ActionWithConfigure)
	if !ok {
		t.Fatalf("action does not implement action.ActionWithConfigure")
	}

	var configureResp action.ConfigureResponse
	configured.Configure(
		context.Background(),
		action.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: client}},
		&configureResp,
	)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("failed to configure action: %v", configureResp.Diagnostics.Errors())
	}

	var schemaResp action.SchemaResponse
	act.Schema(context.Background(), action.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("failed to build schema: %v", schemaResp.Diagnostics.Errors())
	}

	return &csipCfgRisksExportJobTestContext{action: act, schema: schemaResp.Schema, client: client}
}

// invoke runs the action against the given raw config.
func (c *csipCfgRisksExportJobTestContext) invoke(raw tftypes.Value) *action.InvokeResponse {
	var resp action.InvokeResponse
	c.action.Invoke(context.Background(), action.InvokeRequest{Config: tfsdk.Config{Schema: c.schema, Raw: raw}}, &resp)

	return &resp
}

// invokeWithProgress runs the action with a SendProgress callback that
// captures every progress message.
func (c *csipCfgRisksExportJobTestContext) invokeWithProgress(raw tftypes.Value) (*action.InvokeResponse, []string) {
	var messages []string
	var resp action.InvokeResponse
	resp.SendProgress = func(event action.InvokeProgressEvent) {
		messages = append(messages, event.Message)
	}
	c.action.Invoke(context.Background(), action.InvokeRequest{Config: tfsdk.Config{Schema: c.schema, Raw: raw}}, &resp)

	return &resp, messages
}

// TestCsipCfgRisksExportJobMetadataAndSchema verifies the type name and the
// action-specific schema shape: input attributes only, no id, timeouts in
// Blocks.
func TestCsipCfgRisksExportJobMetadataAndSchema(t *testing.T) {
	ctx := newCsipCfgRisksExportJobTestContext(t)

	var metaResp action.MetadataResponse
	ctx.action.Metadata(context.Background(), action.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "tencentcloud_csip_cfg_risks_export_job" {
		t.Errorf("type name = %q, want tencentcloud_csip_cfg_risks_export_job", metaResp.TypeName)
	}

	for _, name := range []string{"member_id", "limit", "offset", "order", "by", "standard_ids", "asset_tag_ids", "result_output_file"} {
		if _, ok := ctx.schema.Attributes[name]; !ok {
			t.Errorf("attribute %q is missing from the schema", name)
		}
	}
	resultOutputFileAttr, ok := ctx.schema.Attributes["result_output_file"].(schema.StringAttribute)
	if !ok {
		t.Error("the result_output_file attribute must be a StringAttribute")
	}
	if !resultOutputFileAttr.Optional || resultOutputFileAttr.Required {
		t.Error("the result_output_file attribute must be Optional and not Required")
	}
	if _, ok := ctx.schema.Blocks["filters"]; !ok {
		t.Error("the filters block must live in Blocks")
	}
	if _, ok := ctx.schema.Attributes["id"]; ok {
		t.Error("an action has no state: the schema must not declare an id attribute")
	}
	if _, ok := ctx.schema.Blocks["timeouts"]; !ok {
		t.Error("the timeouts block must live in Blocks")
	}
}

// TestCsipCfgRisksExportJobInvokeSuccess verifies every input reaches the API
// request and the async export task is waited on.
func TestCsipCfgRisksExportJobInvokeSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipCfgRisksExportJobTestContext(t)
	csipClient := patchCsipCfgRisksExportJobSdkClient(patches, ctx.client)

	testJobId := "89d61637-9917-4e19-b000-58c2a8e1b358"
	limit := int64(100)
	offset := int64(0)
	order := "UpdateTime"
	by := "DESC"

	var captured *csipv20221121.CreateCFGRisksExportJobRequest
	patches.ApplyMethodFunc(csipClient, "CreateCFGRisksExportJobWithContext", func(_ context.Context, request *csipv20221121.CreateCFGRisksExportJobRequest) (*csipv20221121.CreateCFGRisksExportJobResponse, error) {
		captured = request

		return &csipv20221121.CreateCFGRisksExportJobResponse{Response: &csipv20221121.CreateCFGRisksExportJobResponseParams{
			JobId:     csipCfgRisksExportJobStr(testJobId),
			RequestId: csipCfgRisksExportJobStr("fake-request-id"),
		}}, nil
	})
	probe := stubCsipCfgRisksExportJobStatus(patches, csipClient, "SUCCESS")

	filters := []tftypes.Value{
		tftypes.NewValue(csipCfgRisksExportJobFilterType(), map[string]tftypes.Value{
			"name":        tftypes.NewValue(tftypes.String, "Status"),
			"values":      csipCfgRisksExportJobStringList([]string{"SUCCESS", "FAILED"}),
			"exact_match": tftypes.NewValue(tftypes.String, "1"),
		}),
	}

	resp := ctx.invoke(buildCsipCfgRisksExportJobConfig(
		[]string{"mem-68x8x7x65x6x00x"},
		filters,
		&limit, &offset, &order, &by,
		[]int64{csipCfgRisksExportJobTestStandardId},
		[]int64{csipCfgRisksExportJobTestAssetTagId},
		nil,
		csipCfgRisksExportJobStr(csipCfgRisksExportJobTestTimeout),
	))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke failed: %v", resp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateCFGRisksExportJob request is nil")
	}
	if len(captured.MemberId) != 1 || *captured.MemberId[0] != "mem-68x8x7x65x6x00x" {
		t.Errorf("request member_id = %v, want one member id", captured.MemberId)
	}
	if len(captured.Filters) != 1 {
		t.Fatalf("request filters length = %d, want 1", len(captured.Filters))
	}
	if *captured.Filters[0].Name != "Status" {
		t.Errorf("request filters[0].name = %v, want \"Status\"", captured.Filters[0].Name)
	}
	if len(captured.Filters[0].Values) != 2 || *captured.Filters[0].Values[0] != "SUCCESS" || *captured.Filters[0].Values[1] != "FAILED" {
		t.Errorf("request filters[0].values = %v, want [SUCCESS FAILED]", captured.Filters[0].Values)
	}
	if *captured.Filters[0].ExactMatch != "1" {
		t.Errorf("request filters[0].exact_match = %v, want \"1\"", captured.Filters[0].ExactMatch)
	}
	if captured.Limit == nil || *captured.Limit != uint64(limit) {
		t.Errorf("request limit = %v, want %d", captured.Limit, limit)
	}
	if captured.Offset == nil || *captured.Offset != uint64(offset) {
		t.Errorf("request offset = %v, want %d", captured.Offset, offset)
	}
	if captured.Order == nil || *captured.Order != order {
		t.Errorf("request order = %v, want %q", captured.Order, order)
	}
	if captured.By == nil || *captured.By != by {
		t.Errorf("request by = %v, want %q", captured.By, by)
	}
	if len(captured.StandardIDs) != 1 || *captured.StandardIDs[0] != uint64(csipCfgRisksExportJobTestStandardId) {
		t.Errorf("request standard_ids = %v, want one standard id", captured.StandardIDs)
	}
	if len(captured.AssetTagIDs) != 1 || *captured.AssetTagIDs[0] != uint64(csipCfgRisksExportJobTestAssetTagId) {
		t.Errorf("request asset_tag_ids = %v, want one asset tag id", captured.AssetTagIDs)
	}
	if probe.calls < 1 {
		t.Errorf("DescribeExportJobDownloadURL was called %d time(s), want the async wait to poll it", probe.calls)
	}
	if probe.lastJobId != testJobId {
		t.Errorf("status poll job_id = %q, want %q", probe.lastJobId, testJobId)
	}
	// The polling call must address the job the same way the creation call
	// did: the member ids of the creation request have to be passed through,
	// otherwise the job cannot be found in a multi-member organization.
	if len(probe.lastMemberId) != 1 || probe.lastMemberId[0] == nil || *probe.lastMemberId[0] != "mem-68x8x7x65x6x00x" {
		t.Errorf("status poll member_id = %v, want the member ids of the creation call", probe.lastMemberId)
	}
}

// TestCsipCfgRisksExportJobInvokeFailureStatus verifies a job that ends in a
// failure terminal state ends the action with an error even before the
// timeout elapses and writes no result file.
func TestCsipCfgRisksExportJobInvokeFailureStatus(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipCfgRisksExportJobTestContext(t)
	csipClient := patchCsipCfgRisksExportJobSdkClient(patches, ctx.client)

	stubCsipCfgRisksExportJobCreate(patches, csipClient, "job-12345")
	probe := stubCsipCfgRisksExportJobStatus(patches, csipClient, "FAILURE")
	outputPath := filepath.Join(t.TempDir(), "failed.json")

	resp := ctx.invoke(buildCsipCfgRisksExportJobConfig(nil, nil, nil, nil, nil, nil, nil, nil, &outputPath, csipCfgRisksExportJobStr(csipCfgRisksExportJobTestTimeout)))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail when the export job ends with FAILURE")
	}
	if probe.calls < 1 {
		t.Errorf("DescribeExportJobDownloadURL was called %d time(s), want the async wait to poll it", probe.calls)
	}
	assert.NoFileExists(t, outputPath)
}

// TestCsipCfgRisksExportJobInvokeUserCanceledStatus verifies a job that ends
// in the USER_CANCELED terminal state ends the action with an error even
// before the timeout elapses and writes no result file.
func TestCsipCfgRisksExportJobInvokeUserCanceledStatus(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipCfgRisksExportJobTestContext(t)
	csipClient := patchCsipCfgRisksExportJobSdkClient(patches, ctx.client)

	stubCsipCfgRisksExportJobCreate(patches, csipClient, "job-12345")
	probe := stubCsipCfgRisksExportJobStatus(patches, csipClient, "USER_CANCELED")
	outputPath := filepath.Join(t.TempDir(), "canceled.json")

	resp := ctx.invoke(buildCsipCfgRisksExportJobConfig(nil, nil, nil, nil, nil, nil, nil, nil, &outputPath, csipCfgRisksExportJobStr(csipCfgRisksExportJobTestTimeout)))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail when the export job ends with USER_CANCELED")
	}
	if probe.calls < 1 {
		t.Errorf("DescribeExportJobDownloadURL was called %d time(s), want the async wait to poll it", probe.calls)
	}
	assert.NoFileExists(t, outputPath)
}

// TestCsipCfgRisksExportJobInvokeApiError verifies an API failure surfaces as
// an error diagnostic.
func TestCsipCfgRisksExportJobInvokeApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipCfgRisksExportJobTestContext(t)
	csipClient := patchCsipCfgRisksExportJobSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(csipClient, "CreateCFGRisksExportJobWithContext", func(_ context.Context, request *csipv20221121.CreateCFGRisksExportJobRequest) (*csipv20221121.CreateCFGRisksExportJobResponse, error) {
		return nil, fmt.Errorf("create export job failed")
	})
	outputPath := filepath.Join(t.TempDir(), "api-error.json")

	resp := ctx.invoke(buildCsipCfgRisksExportJobConfig(nil, nil, nil, nil, nil, nil, nil, nil, &outputPath, nil))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail on an API error")
	}
	assert.NoFileExists(t, outputPath)
}

// TestCsipCfgRisksExportJobInvokeWaitTimeout verifies a job that never
// reaches its terminal state ends the action with an error once the short
// user timeout elapses — this exercises the `timeouts` block end to end — and
// writes no result file.
func TestCsipCfgRisksExportJobInvokeWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipCfgRisksExportJobTestContext(t)
	csipClient := patchCsipCfgRisksExportJobSdkClient(patches, ctx.client)
	stubCsipCfgRisksExportJobCreate(patches, csipClient, "job-12345")
	stubCsipCfgRisksExportJobStatus(patches, csipClient, "RUNNING")
	outputPath := filepath.Join(t.TempDir(), "timeout.json")

	resp := ctx.invoke(buildCsipCfgRisksExportJobConfig(nil, nil, nil, nil, nil, nil, nil, nil, &outputPath, csipCfgRisksExportJobStr(csipCfgRisksExportJobTestTimeout)))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail when the export job never reaches its terminal state")
	}
	assert.NoFileExists(t, outputPath)
}

const csipCfgRisksExportJobTestJobId = "job-12345"

// csipCfgRisksExportJobSuccessStubs stubs a create + SUCCESS poll returning a
// non-empty pre-signed DownloadURL.
func csipCfgRisksExportJobSuccessStubs(patches *gomonkey.Patches, csipClient *csipv20221121.Client) {
	stubCsipCfgRisksExportJobCreate(patches, csipClient, csipCfgRisksExportJobTestJobId)
	stubCsipCfgRisksExportJobStatus(patches, csipClient, "SUCCESS")
}

// TestCsipCfgRisksExportJobInvokeWritesResultOutputFile verifies that a
// successful job with result_output_file writes valid JSON with the expected
// fields (including the signed download_url from the poll response).
func TestCsipCfgRisksExportJobInvokeWritesResultOutputFile(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipCfgRisksExportJobTestContext(t)
	csipClient := patchCsipCfgRisksExportJobSdkClient(patches, ctx.client)
	csipCfgRisksExportJobSuccessStubs(patches, csipClient)

	outputPath := filepath.Join(t.TempDir(), "result.json")
	resp := ctx.invoke(buildCsipCfgRisksExportJobConfig(nil, nil, nil, nil, nil, nil, nil, nil, &outputPath, csipCfgRisksExportJobStr(csipCfgRisksExportJobTestTimeout)))

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	content, err := os.ReadFile(outputPath)
	assert.NoError(t, err)

	var payload map[string]interface{}
	assert.NoError(t, json.Unmarshal(content, &payload))
	assert.Equal(t, csipCfgRisksExportJobTestJobId, payload["job_id"])
	assert.Equal(t, "SUCCESS", payload["export_status"])
	assert.Equal(t, "https://example.com/export?signature=fake", payload["download_url"])
	assert.Len(t, payload, 3)
}

// TestCsipCfgRisksExportJobInvokeProgressReportsJobId verifies that
// SendProgress receives messages containing the job id and export status and
// never leaks the signed download URL.
func TestCsipCfgRisksExportJobInvokeProgressReportsJobId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipCfgRisksExportJobTestContext(t)
	csipClient := patchCsipCfgRisksExportJobSdkClient(patches, ctx.client)
	csipCfgRisksExportJobSuccessStubs(patches, csipClient)

	resp, messages := ctx.invokeWithProgress(buildCsipCfgRisksExportJobConfig(nil, nil, nil, nil, nil, nil, nil, nil, nil, csipCfgRisksExportJobStr(csipCfgRisksExportJobTestTimeout)))

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)
	assert.NotEmpty(t, messages)

	foundJobId := false
	foundExportStatus := false
	for _, msg := range messages {
		assert.NotContains(t, msg, "signature=fake", "progress output must not print the signed download URL")
		assert.NotContains(t, msg, "https://example.com/export", "progress output must not print the signed download URL")
		if strings.Contains(msg, csipCfgRisksExportJobTestJobId) {
			foundJobId = true
		}
		if strings.Contains(msg, "SUCCESS") {
			foundExportStatus = true
		}
	}
	assert.True(t, foundJobId, "expected a progress message containing job id %q, got: %v", csipCfgRisksExportJobTestJobId, messages)
	assert.True(t, foundExportStatus, "expected a progress message containing export status SUCCESS, got: %v", messages)
}

// TestCsipCfgRisksExportJobInvokeNoResultOutputFileByDefault verifies that
// omitting result_output_file succeeds without creating or touching any file
// in the working directory.
func TestCsipCfgRisksExportJobInvokeNoResultOutputFileByDefault(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	workDir := t.TempDir()
	t.Chdir(workDir)

	ctx := newCsipCfgRisksExportJobTestContext(t)
	csipClient := patchCsipCfgRisksExportJobSdkClient(patches, ctx.client)
	csipCfgRisksExportJobSuccessStubs(patches, csipClient)

	resp := ctx.invoke(buildCsipCfgRisksExportJobConfig(nil, nil, nil, nil, nil, nil, nil, nil, nil, csipCfgRisksExportJobStr(csipCfgRisksExportJobTestTimeout)))

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	entries, err := os.ReadDir(workDir)
	assert.NoError(t, err)
	assert.Empty(t, entries, "no file must be written when result_output_file is omitted")
}

// TestCsipCfgRisksExportJobInvokeResultOutputFileWriteError verifies that a
// failure to write result_output_file surfaces an explicit error diagnostic
// mentioning the job even though the cloud job succeeded.
func TestCsipCfgRisksExportJobInvokeResultOutputFileWriteError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCsipCfgRisksExportJobTestContext(t)
	csipClient := patchCsipCfgRisksExportJobSdkClient(patches, ctx.client)
	csipCfgRisksExportJobSuccessStubs(patches, csipClient)

	// Passing an existing directory makes tccommon.WriteToFile fail.
	outputPath := t.TempDir()
	resp := ctx.invoke(buildCsipCfgRisksExportJobConfig(nil, nil, nil, nil, nil, nil, nil, nil, &outputPath, csipCfgRisksExportJobStr(csipCfgRisksExportJobTestTimeout)))

	assert.True(t, resp.Diagnostics.HasError())
	assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "writing csip cfg risks export job result")
	assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), csipCfgRisksExportJobTestJobId)
}
