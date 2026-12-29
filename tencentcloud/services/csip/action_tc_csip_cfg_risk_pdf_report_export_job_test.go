package csip_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	actiontimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/action/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/action"
	action_schema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	csipv20221121 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcsip "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/csip"
)

const (
	csipCfgRiskPDFReportExportJobTestJobId     = "job-12345"
	csipCfgRiskPDFReportExportJobTestTimeoutS  = "5s"
	csipCfgRiskPDFReportExportJobTestTimeoutMs = "1ms"
)

func csipCfgRiskPDFReportExportJobStr(s string) *string { return &s }

func csipCfgRiskPDFReportExportJobInt64Ptr(v int64) *int64 { return &v }

func csipCfgRiskPDFReportExportJobUint64Ptr(v uint64) *uint64 { return &v }

// csipCfgRiskPDFReportExportJobSchema returns the framework action schema used
// to build the raw config value.
func csipCfgRiskPDFReportExportJobSchema(t *testing.T) action_schema.Schema {
	a := svcsip.NewCsipCfgRiskPDFReportExportJob()
	schemaResp := &action.SchemaResponse{}
	a.Schema(context.Background(), action.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("failed to build action schema: %v", schemaResp.Diagnostics)
	}
	return schemaResp.Schema
}

// csipCfgRiskPDFReportExportJobTimeoutsType mirrors the `timeouts` block of the
// schema.
func csipCfgRiskPDFReportExportJobTimeoutsType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"invoke": tftypes.String,
		},
	}
}

// csipCfgRiskPDFReportExportJobFilterType mirrors one filters element.
func csipCfgRiskPDFReportExportJobFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":        tftypes.String,
			"values":      tftypes.Set{ElementType: tftypes.String},
			"exact_match": tftypes.String,
		},
	}
}

// csipCfgRiskPDFReportExportJobConfigType mirrors EVERY attribute and block of
// the schema.
func csipCfgRiskPDFReportExportJobConfigType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"standard_id":   tftypes.Number,
			"member_id":     tftypes.Set{ElementType: tftypes.String},
			"filters":       tftypes.Set{ElementType: csipCfgRiskPDFReportExportJobFilterType()},
			"limit":         tftypes.Number,
			"offset":        tftypes.Number,
			"order":         tftypes.String,
			"by":            tftypes.String,
			"asset_tag_ids": tftypes.Set{ElementType: tftypes.Number},
			"timeouts":      csipCfgRiskPDFReportExportJobTimeoutsType(),
		},
	}
}

// csipCfgRiskPDFReportExportJobConfigValue carries the inputs of one invoke.
// A nil pointer leaves the attribute unset.
type csipCfgRiskPDFReportExportJobConfigValue struct {
	standardId  *int64
	memberIds   []string
	filters     []tftypes.Value
	limit       *int64
	offset      *int64
	order       *string
	by          *string
	assetTagIds []int64
	invoke      *string
}

// buildCsipCfgRiskPDFReportExportJobRaw builds the raw tftypes value mirroring
// the schema; unset inputs are null.
func buildCsipCfgRiskPDFReportExportJobRaw(v csipCfgRiskPDFReportExportJobConfigValue) tftypes.Value {
	var standardId interface{}
	if v.standardId != nil {
		standardId = *v.standardId
	}

	var memberIds interface{}
	if len(v.memberIds) > 0 {
		elems := make([]tftypes.Value, 0, len(v.memberIds))
		for _, m := range v.memberIds {
			elems = append(elems, tftypes.NewValue(tftypes.String, m))
		}
		memberIds = elems
	}

	var filters interface{}
	if len(v.filters) > 0 {
		filters = v.filters
	}

	var limit interface{}
	if v.limit != nil {
		limit = *v.limit
	}

	var offset interface{}
	if v.offset != nil {
		offset = *v.offset
	}

	var order interface{}
	if v.order != nil {
		order = *v.order
	}

	var by interface{}
	if v.by != nil {
		by = *v.by
	}

	var assetTagIds interface{}
	if len(v.assetTagIds) > 0 {
		elems := make([]tftypes.Value, 0, len(v.assetTagIds))
		for _, tag := range v.assetTagIds {
			elems = append(elems, tftypes.NewValue(tftypes.Number, tag))
		}
		assetTagIds = elems
	}

	timeouts := tftypes.NewValue(csipCfgRiskPDFReportExportJobTimeoutsType(), nil)
	if v.invoke != nil {
		timeouts = tftypes.NewValue(csipCfgRiskPDFReportExportJobTimeoutsType(), map[string]tftypes.Value{
			"invoke": tftypes.NewValue(tftypes.String, *v.invoke),
		})
	}

	return tftypes.NewValue(csipCfgRiskPDFReportExportJobConfigType(), map[string]tftypes.Value{
		"standard_id":   tftypes.NewValue(tftypes.Number, standardId),
		"member_id":     tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, memberIds),
		"filters":       tftypes.NewValue(tftypes.Set{ElementType: csipCfgRiskPDFReportExportJobFilterType()}, filters),
		"limit":         tftypes.NewValue(tftypes.Number, limit),
		"offset":        tftypes.NewValue(tftypes.Number, offset),
		"order":         tftypes.NewValue(tftypes.String, order),
		"by":            tftypes.NewValue(tftypes.String, by),
		"asset_tag_ids": tftypes.NewValue(tftypes.Set{ElementType: tftypes.Number}, assetTagIds),
		"timeouts":      timeouts,
	})
}

// csipCfgRiskPDFReportExportJobFilterValue builds one filters element.
func csipCfgRiskPDFReportExportJobFilterValue(name string, values []string, exactMatch string) tftypes.Value {
	var valuesVal interface{}
	if len(values) > 0 {
		elems := make([]tftypes.Value, 0, len(values))
		for _, v := range values {
			elems = append(elems, tftypes.NewValue(tftypes.String, v))
		}
		valuesVal = elems
	}

	return tftypes.NewValue(csipCfgRiskPDFReportExportJobFilterType(), map[string]tftypes.Value{
		"name":        tftypes.NewValue(tftypes.String, name),
		"values":      tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, valuesVal),
		"exact_match": tftypes.NewValue(tftypes.String, exactMatch),
	})
}

// newCsipCfgRiskPDFReportExportJobTestAction returns the configured action.
func newCsipCfgRiskPDFReportExportJobTestAction(t *testing.T, client *connectivity.TencentCloudClient) action.Action {
	t.Helper()

	impl := svcsip.NewCsipCfgRiskPDFReportExportJob()
	configured, ok := impl.(action.ActionWithConfigure)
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

	return impl
}

// invokeCsipCfgRiskPDFReportExportJob runs the action against the given raw
// config value.
func invokeCsipCfgRiskPDFReportExportJob(t *testing.T, a action.Action, raw tftypes.Value) *action.InvokeResponse {
	t.Helper()

	var resp action.InvokeResponse
	a.Invoke(context.Background(), action.InvokeRequest{
		Config: tfsdk.Config{Schema: csipCfgRiskPDFReportExportJobSchema(t), Raw: raw},
	}, &resp)

	return &resp
}

// go test ./tencentcloud/services/csip/ -run "TestCsipCfgRiskPDFReportExportJob" -v -count=1 -gcflags="all=-l"

// TestCsipCfgRiskPDFReportExportJobMetadataAndSchema verifies the type name and
// the action-specific schema shape: no id attribute, timeouts in Blocks.
func TestCsipCfgRiskPDFReportExportJobMetadataAndSchema(t *testing.T) {
	a := svcsip.NewCsipCfgRiskPDFReportExportJob()

	metaResp := &action.MetadataResponse{}
	a.Metadata(context.Background(), action.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_csip_cfg_risk_pdf_report_export_job", metaResp.TypeName)

	schemaResp := &action.SchemaResponse{}
	a.Schema(context.Background(), action.SchemaRequest{}, schemaResp)
	assert.False(t, schemaResp.Diagnostics.HasError())

	attrs := schemaResp.Schema.Attributes
	assert.Contains(t, attrs, "standard_id")
	standardIdAttr, ok := attrs["standard_id"].(action_schema.Int64Attribute)
	assert.True(t, ok)
	assert.True(t, standardIdAttr.Required)

	assert.Contains(t, attrs, "member_id")
	assert.Contains(t, attrs, "filters")
	assert.Contains(t, attrs, "limit")
	assert.Contains(t, attrs, "offset")
	assert.Contains(t, attrs, "order")
	assert.Contains(t, attrs, "by")
	assert.Contains(t, attrs, "asset_tag_ids")

	// An action has no state: the schema must not declare an id attribute.
	assert.NotContains(t, attrs, "id")

	assert.Contains(t, schemaResp.Schema.Blocks, "timeouts")
	timeoutsBlock, ok := schemaResp.Schema.Blocks["timeouts"].(action_schema.SingleNestedBlock)
	assert.True(t, ok)
	assert.IsType(t, actiontimeouts.Type{}, timeoutsBlock.CustomType)
}

// TestCsipCfgRiskPDFReportExportJobInvokeSuccess verifies every input reaches
// the API request and the async export job is waited on.
func TestCsipCfgRiskPDFReportExportJobInvokeSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	var captured *csipv20221121.CreateCFGRiskPDFReportExportJobRequest
	patches.ApplyMethodFunc(csipClient, "CreateCFGRiskPDFReportExportJob", func(request *csipv20221121.CreateCFGRiskPDFReportExportJobRequest) (*csipv20221121.CreateCFGRiskPDFReportExportJobResponse, error) {
		captured = request

		return &csipv20221121.CreateCFGRiskPDFReportExportJobResponse{
			Response: &csipv20221121.CreateCFGRiskPDFReportExportJobResponseParams{
				JobId:     csipCfgRiskPDFReportExportJobStr(csipCfgRiskPDFReportExportJobTestJobId),
				RequestId: csipCfgRiskPDFReportExportJobStr("fake-request-id"),
			},
		}, nil
	})

	var capturedPoll *csipv20221121.DescribeExportJobDownloadURLRequest
	patches.ApplyMethodFunc(csipClient, "DescribeExportJobDownloadURL", func(request *csipv20221121.DescribeExportJobDownloadURLRequest) (*csipv20221121.DescribeExportJobDownloadURLResponse, error) {
		capturedPoll = request

		return &csipv20221121.DescribeExportJobDownloadURLResponse{
			Response: &csipv20221121.DescribeExportJobDownloadURLResponseParams{
				ExportStatus: csipCfgRiskPDFReportExportJobStr("SUCCESS"),
				RequestId:    csipCfgRiskPDFReportExportJobStr("fake-request-id"),
			},
		}, nil
	})

	a := newCsipCfgRiskPDFReportExportJobTestAction(t, client)
	limit, offset := int64(10), int64(0)
	resp := invokeCsipCfgRiskPDFReportExportJob(t, a, buildCsipCfgRiskPDFReportExportJobRaw(csipCfgRiskPDFReportExportJobConfigValue{
		standardId:  csipCfgRiskPDFReportExportJobInt64Ptr(100646),
		memberIds:   []string{"mem-xxxx"},
		filters:     []tftypes.Value{csipCfgRiskPDFReportExportJobFilterValue("Status", []string{"CHECKING"}, "1")},
		limit:       &limit,
		offset:      &offset,
		order:       csipCfgRiskPDFReportExportJobStr("DESC"),
		by:          csipCfgRiskPDFReportExportJobStr("RiskCount"),
		assetTagIds: []int64{110001},
		invoke:      csipCfgRiskPDFReportExportJobStr(csipCfgRiskPDFReportExportJobTestTimeoutS),
	}))

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	assert.NotNil(t, captured)
	assert.Equal(t, uint64(100646), *captured.StandardID)
	assert.Equal(t, []*string{csipCfgRiskPDFReportExportJobStr("mem-xxxx")}, captured.MemberId)
	assert.Len(t, captured.Filters, 1)
	assert.Equal(t, "Status", *captured.Filters[0].Name)
	assert.Equal(t, []*string{csipCfgRiskPDFReportExportJobStr("CHECKING")}, captured.Filters[0].Values)
	assert.Equal(t, "1", *captured.Filters[0].ExactMatch)
	assert.Equal(t, uint64(10), *captured.Limit)
	assert.Equal(t, uint64(0), *captured.Offset)
	assert.Equal(t, "DESC", *captured.Order)
	assert.Equal(t, "RiskCount", *captured.By)
	assert.Equal(t, []*uint64{csipCfgRiskPDFReportExportJobUint64Ptr(110001)}, captured.AssetTagIDs)

	assert.NotNil(t, capturedPoll)
	assert.Equal(t, csipCfgRiskPDFReportExportJobTestJobId, *capturedPoll.JobID)
	assert.Equal(t, []*string{csipCfgRiskPDFReportExportJobStr("mem-xxxx")}, capturedPoll.MemberId)
}

// TestCsipCfgRiskPDFReportExportJobInvokeMissingStandardId verifies a missing
// required input fails before any API is called.
func TestCsipCfgRiskPDFReportExportJobInvokeMissingStandardId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	called := false
	patches.ApplyMethodFunc(csipClient, "CreateCFGRiskPDFReportExportJob", func(request *csipv20221121.CreateCFGRiskPDFReportExportJobRequest) (*csipv20221121.CreateCFGRiskPDFReportExportJobResponse, error) {
		called = true

		return nil, fmt.Errorf("must not be called")
	})

	a := newCsipCfgRiskPDFReportExportJobTestAction(t, client)
	resp := invokeCsipCfgRiskPDFReportExportJob(t, a, buildCsipCfgRiskPDFReportExportJobRaw(csipCfgRiskPDFReportExportJobConfigValue{}))

	assert.True(t, resp.Diagnostics.HasError())
	assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Missing standard_id")
	assert.False(t, called)
}

// TestCsipCfgRiskPDFReportExportJobInvokeApiError verifies an API failure
// surfaces as an error diagnostic.
func TestCsipCfgRiskPDFReportExportJobInvokeApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	patches.ApplyMethodFunc(csipClient, "CreateCFGRiskPDFReportExportJob", func(request *csipv20221121.CreateCFGRiskPDFReportExportJobRequest) (*csipv20221121.CreateCFGRiskPDFReportExportJobResponse, error) {
		return nil, fmt.Errorf("[TencentCloudSDKError] Code=InvalidParameterValue, Message=standard id not found")
	})

	a := newCsipCfgRiskPDFReportExportJobTestAction(t, client)
	resp := invokeCsipCfgRiskPDFReportExportJob(t, a, buildCsipCfgRiskPDFReportExportJobRaw(csipCfgRiskPDFReportExportJobConfigValue{
		standardId: csipCfgRiskPDFReportExportJobInt64Ptr(100646),
		invoke:     csipCfgRiskPDFReportExportJobStr(csipCfgRiskPDFReportExportJobTestTimeoutS),
	}))

	assert.True(t, resp.Diagnostics.HasError())
	assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "creating csip cfg risk pdf report export job")
	assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "InvalidParameterValue")
}

// TestCsipCfgRiskPDFReportExportJobInvokeWaitFailed verifies the FAILURE
// terminal status aborts the action with an error.
func TestCsipCfgRiskPDFReportExportJobInvokeWaitFailed(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	patches.ApplyMethodFunc(csipClient, "CreateCFGRiskPDFReportExportJob", func(request *csipv20221121.CreateCFGRiskPDFReportExportJobRequest) (*csipv20221121.CreateCFGRiskPDFReportExportJobResponse, error) {
		return &csipv20221121.CreateCFGRiskPDFReportExportJobResponse{
			Response: &csipv20221121.CreateCFGRiskPDFReportExportJobResponseParams{
				JobId:     csipCfgRiskPDFReportExportJobStr(csipCfgRiskPDFReportExportJobTestJobId),
				RequestId: csipCfgRiskPDFReportExportJobStr("fake-request-id"),
			},
		}, nil
	})

	patches.ApplyMethodFunc(csipClient, "DescribeExportJobDownloadURL", func(request *csipv20221121.DescribeExportJobDownloadURLRequest) (*csipv20221121.DescribeExportJobDownloadURLResponse, error) {
		return &csipv20221121.DescribeExportJobDownloadURLResponse{
			Response: &csipv20221121.DescribeExportJobDownloadURLResponseParams{
				ExportStatus: csipCfgRiskPDFReportExportJobStr("FAILURE"),
				RequestId:    csipCfgRiskPDFReportExportJobStr("fake-request-id"),
			},
		}, nil
	})

	a := newCsipCfgRiskPDFReportExportJobTestAction(t, client)
	resp := invokeCsipCfgRiskPDFReportExportJob(t, a, buildCsipCfgRiskPDFReportExportJobRaw(csipCfgRiskPDFReportExportJobConfigValue{
		standardId: csipCfgRiskPDFReportExportJobInt64Ptr(100646),
		invoke:     csipCfgRiskPDFReportExportJobStr(csipCfgRiskPDFReportExportJobTestTimeoutS),
	}))

	assert.True(t, resp.Diagnostics.HasError())
	assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "waiting for csip cfg risk pdf report export job")
}

// TestCsipCfgRiskPDFReportExportJobInvokeWaitUserCanceled verifies that the
// USER_CANCELED status (part of the documented execution-result enum) is
// treated as a failure terminal state: the wait aborts immediately with an
// error instead of spinning the retry loop until the timeout elapses.
func TestCsipCfgRiskPDFReportExportJobInvokeWaitUserCanceled(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	patches.ApplyMethodFunc(csipClient, "CreateCFGRiskPDFReportExportJob", func(request *csipv20221121.CreateCFGRiskPDFReportExportJobRequest) (*csipv20221121.CreateCFGRiskPDFReportExportJobResponse, error) {
		return &csipv20221121.CreateCFGRiskPDFReportExportJobResponse{
			Response: &csipv20221121.CreateCFGRiskPDFReportExportJobResponseParams{
				JobId:     csipCfgRiskPDFReportExportJobStr(csipCfgRiskPDFReportExportJobTestJobId),
				RequestId: csipCfgRiskPDFReportExportJobStr("fake-request-id"),
			},
		}, nil
	})

	patches.ApplyMethodFunc(csipClient, "DescribeExportJobDownloadURL", func(request *csipv20221121.DescribeExportJobDownloadURLRequest) (*csipv20221121.DescribeExportJobDownloadURLResponse, error) {
		return &csipv20221121.DescribeExportJobDownloadURLResponse{
			Response: &csipv20221121.DescribeExportJobDownloadURLResponseParams{
				ExportStatus: csipCfgRiskPDFReportExportJobStr("USER_CANCELED"),
				RequestId:    csipCfgRiskPDFReportExportJobStr("fake-request-id"),
			},
		}, nil
	})

	a := newCsipCfgRiskPDFReportExportJobTestAction(t, client)
	resp := invokeCsipCfgRiskPDFReportExportJob(t, a, buildCsipCfgRiskPDFReportExportJobRaw(csipCfgRiskPDFReportExportJobConfigValue{
		standardId: csipCfgRiskPDFReportExportJobInt64Ptr(6),
		invoke:     csipCfgRiskPDFReportExportJobStr(csipCfgRiskPDFReportExportJobTestTimeoutS),
	}))

	assert.True(t, resp.Diagnostics.HasError())
	assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "waiting for csip cfg risk pdf report export job")
}

// TestCsipCfgRiskPDFReportExportJobInvokeWaitTimeout verifies a job that never
// reaches its terminal state ends the action with an error once the short user
// timeout elapses — this exercises the `timeouts` block end to end.
func TestCsipCfgRiskPDFReportExportJobInvokeWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipClient", csipClient)

	patches.ApplyMethodFunc(csipClient, "CreateCFGRiskPDFReportExportJob", func(request *csipv20221121.CreateCFGRiskPDFReportExportJobRequest) (*csipv20221121.CreateCFGRiskPDFReportExportJobResponse, error) {
		return &csipv20221121.CreateCFGRiskPDFReportExportJobResponse{
			Response: &csipv20221121.CreateCFGRiskPDFReportExportJobResponseParams{
				JobId:     csipCfgRiskPDFReportExportJobStr(csipCfgRiskPDFReportExportJobTestJobId),
				RequestId: csipCfgRiskPDFReportExportJobStr("fake-request-id"),
			},
		}, nil
	})

	patches.ApplyMethodFunc(csipClient, "DescribeExportJobDownloadURL", func(request *csipv20221121.DescribeExportJobDownloadURLRequest) (*csipv20221121.DescribeExportJobDownloadURLResponse, error) {
		return &csipv20221121.DescribeExportJobDownloadURLResponse{
			Response: &csipv20221121.DescribeExportJobDownloadURLResponseParams{
				ExportStatus: csipCfgRiskPDFReportExportJobStr("RUNNING"),
				RequestId:    csipCfgRiskPDFReportExportJobStr("fake-request-id"),
			},
		}, nil
	})

	a := newCsipCfgRiskPDFReportExportJobTestAction(t, client)
	resp := invokeCsipCfgRiskPDFReportExportJob(t, a, buildCsipCfgRiskPDFReportExportJobRaw(csipCfgRiskPDFReportExportJobConfigValue{
		standardId: csipCfgRiskPDFReportExportJobInt64Ptr(100646),
		invoke:     csipCfgRiskPDFReportExportJobStr(csipCfgRiskPDFReportExportJobTestTimeoutMs),
	}))

	assert.True(t, resp.Diagnostics.HasError())
	assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "waiting for csip cfg risk pdf report export job")
}
