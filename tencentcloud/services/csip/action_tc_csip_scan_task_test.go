package csip_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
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

func csipScanTaskStr(s string) *string    { return &s }
func csipScanTaskUint64(v uint64) *uint64 { return &v }

// csipScanTaskSchema returns the framework action schema used to build the
// raw config value.
func csipScanTaskSchema(t *testing.T) action_schema.Schema {
	t.Helper()

	a := svcsip.NewCsipScanTask()
	schemaResp := &action.SchemaResponse{}
	a.Schema(context.Background(), action.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("failed to build action schema: %v", schemaResp.Diagnostics)
	}

	return schemaResp.Schema
}

// csipScanTaskConfigType mirrors every attribute of the action schema.
func csipScanTaskConfigType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"member_id":    tftypes.List{ElementType: tftypes.String},
			"task_mode":    tftypes.Number,
			"rule_ids":     tftypes.List{ElementType: tftypes.String},
			"standard_ids": tftypes.List{ElementType: tftypes.Number},
		},
	}
}

// buildCsipScanTaskRawValue builds the raw config: nil values leave the
// corresponding attribute unset.
func buildCsipScanTaskRawValue(memberIds []string, taskMode interface{}, ruleIds []string, standardIds []interface{}) tftypes.Value {
	memberIdVal := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)
	if memberIds != nil {
		values := make([]tftypes.Value, 0, len(memberIds))
		for _, v := range memberIds {
			values = append(values, tftypes.NewValue(tftypes.String, v))
		}
		memberIdVal = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, values)
	}

	var taskModeVal interface{}
	if taskMode != nil {
		taskModeVal = taskMode
	}

	ruleIdsVal := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)
	if ruleIds != nil {
		values := make([]tftypes.Value, 0, len(ruleIds))
		for _, v := range ruleIds {
			values = append(values, tftypes.NewValue(tftypes.String, v))
		}
		ruleIdsVal = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, values)
	}

	standardIdsVal := tftypes.NewValue(tftypes.List{ElementType: tftypes.Number}, nil)
	if standardIds != nil {
		values := make([]tftypes.Value, 0, len(standardIds))
		for _, v := range standardIds {
			values = append(values, tftypes.NewValue(tftypes.Number, v))
		}
		standardIdsVal = tftypes.NewValue(tftypes.List{ElementType: tftypes.Number}, values)
	}

	return tftypes.NewValue(csipScanTaskConfigType(), map[string]tftypes.Value{
		"member_id":    memberIdVal,
		"task_mode":    tftypes.NewValue(tftypes.Number, taskModeVal),
		"rule_ids":     ruleIdsVal,
		"standard_ids": standardIdsVal,
	})
}

// newCsipScanTaskInvokeRequest builds an InvokeRequest from a raw config.
func newCsipScanTaskInvokeRequest(t *testing.T, raw tftypes.Value) action.InvokeRequest {
	t.Helper()

	return action.InvokeRequest{
		Config: tfsdk.Config{Schema: csipScanTaskSchema(t), Raw: raw},
	}
}

// setCsipScanTaskClient wires the action to a configured mock client.
func setCsipScanTaskClient(a *svcsip.CsipScanTask, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := action.ConfigureRequest{ProviderData: meta}
	configureResp := &action.ConfigureResponse{}
	a.Configure(context.Background(), configureReq, configureResp)
}

// go test ./tencentcloud/services/csip/ -run "TestCsipScanTask" -v -count=1 -gcflags="all=-l"

// TestCsipScanTask_MetadataAndSchema verifies the type name and the
// action-specific schema shape: input attributes only, no id.
func TestCsipScanTask_MetadataAndSchema(t *testing.T) {
	aImpl := svcsip.NewCsipScanTask()
	a := aImpl.(*svcsip.CsipScanTask)

	var metaResp action.MetadataResponse
	a.Metadata(context.Background(), action.MetadataRequest{}, &metaResp)
	assert.Equal(t, "tencentcloud_csip_scan_task", metaResp.TypeName)

	s := csipScanTaskSchema(t)
	if _, ok := s.Attributes["id"]; ok {
		t.Error("an action has no state: the schema must not declare an id attribute")
	}

	memberId, ok := s.Attributes["member_id"].(action_schema.ListAttribute)
	if !ok || !memberId.Optional {
		t.Error("member_id must be an Optional list attribute")
	}
	taskMode, ok := s.Attributes["task_mode"].(action_schema.Int64Attribute)
	if !ok || !taskMode.Optional {
		t.Error("task_mode must be an Optional int64 attribute")
	}
	ruleIDs, ok := s.Attributes["rule_ids"].(action_schema.ListAttribute)
	if !ok || !ruleIDs.Optional {
		t.Error("rule_ids must be an Optional list attribute")
	}
	standardIDs, ok := s.Attributes["standard_ids"].(action_schema.ListAttribute)
	if !ok || !standardIDs.Optional {
		t.Error("standard_ids must be an Optional list attribute")
	}
}

// TestCsipScanTask_Invoke_Success verifies every configured input reaches
// the API request.
func TestCsipScanTask_Invoke_Success(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	var gotRequest *csipv20221121.CreateScanTaskRequest
	patches.ApplyMethodFunc(csipClient, "CreateScanTaskWithContext", func(_ context.Context, request *csipv20221121.CreateScanTaskRequest) (*csipv20221121.CreateScanTaskResponse, error) {
		gotRequest = request

		resp := csipv20221121.NewCreateScanTaskResponse()
		resp.Response = &csipv20221121.CreateScanTaskResponseParams{
			TaskID:    csipScanTaskStr("csip-sxste"),
			RequestId: csipScanTaskStr("fake-request-id"),
		}
		return resp, nil
	})

	aImpl := svcsip.NewCsipScanTask()
	a := aImpl.(*svcsip.CsipScanTask)
	setCsipScanTaskClient(a, client)

	req := newCsipScanTaskInvokeRequest(t,
		buildCsipScanTaskRawValue([]string{"mem-6wfo0fzks3", "mem-85fo0fzks4"}, 3, []string{"tc_003"}, []interface{}{3, 5}))
	resp := &action.InvokeResponse{}
	a.Invoke(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	assert.NotNil(t, gotRequest)
	assert.Equal(t, []*string{csipScanTaskStr("mem-6wfo0fzks3"), csipScanTaskStr("mem-85fo0fzks4")}, gotRequest.MemberId)
	assert.Equal(t, uint64(3), *gotRequest.TaskMode)
	assert.Equal(t, []*string{csipScanTaskStr("tc_003")}, gotRequest.RuleIDs)
	assert.Equal(t, []*uint64{csipScanTaskUint64(3), csipScanTaskUint64(5)}, gotRequest.StandardIDs)
}

// TestCsipScanTask_Invoke_EmptyConfig verifies an all-null config sends no
// request fields (the API applies its own defaults).
func TestCsipScanTask_Invoke_EmptyConfig(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	var gotRequest *csipv20221121.CreateScanTaskRequest
	patches.ApplyMethodFunc(csipClient, "CreateScanTaskWithContext", func(_ context.Context, request *csipv20221121.CreateScanTaskRequest) (*csipv20221121.CreateScanTaskResponse, error) {
		gotRequest = request

		resp := csipv20221121.NewCreateScanTaskResponse()
		resp.Response = &csipv20221121.CreateScanTaskResponseParams{
			TaskID:    csipScanTaskStr("csip-sxste"),
			RequestId: csipScanTaskStr("fake-request-id"),
		}
		return resp, nil
	})

	aImpl := svcsip.NewCsipScanTask()
	a := aImpl.(*svcsip.CsipScanTask)
	setCsipScanTaskClient(a, client)

	req := newCsipScanTaskInvokeRequest(t, buildCsipScanTaskRawValue(nil, nil, nil, nil))
	resp := &action.InvokeResponse{}
	a.Invoke(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	assert.NotNil(t, gotRequest)
	assert.Nil(t, gotRequest.MemberId)
	assert.Nil(t, gotRequest.TaskMode)
	assert.Nil(t, gotRequest.RuleIDs)
	assert.Nil(t, gotRequest.StandardIDs)
}

// TestCsipScanTask_Invoke_ApiError verifies an API failure surfaces as an
// error diagnostic.
func TestCsipScanTask_Invoke_ApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	csipClient := &csipv20221121.Client{}
	patches.ApplyMethodReturn(client, "UseCsipV20221121Client", csipClient)

	patches.ApplyMethodFunc(csipClient, "CreateScanTaskWithContext", func(_ context.Context, request *csipv20221121.CreateScanTaskRequest) (*csipv20221121.CreateScanTaskResponse, error) {
		return nil, fmt.Errorf("[TencentCloudSDKError] Code=InvalidParameterValue, Message=invalid task mode")
	})

	aImpl := svcsip.NewCsipScanTask()
	a := aImpl.(*svcsip.CsipScanTask)
	setCsipScanTaskClient(a, client)

	req := newCsipScanTaskInvokeRequest(t,
		buildCsipScanTaskRawValue(nil, 3, nil, nil))
	resp := &action.InvokeResponse{}
	a.Invoke(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError())
	assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "creating CSIP scan task")
	assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "InvalidParameterValue")
}
