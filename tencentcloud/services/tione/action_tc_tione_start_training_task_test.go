package tione_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

const (
	tioneStartTrainingTaskTestId          = "train-23091792777383936"
	tioneStartTrainingTaskTestTiProjectId = "tf-example-project"
	tioneStartTrainingTaskTestInvokeTmo   = "5s"
)

// tioneStartTrainingTaskTimeoutsType mirrors the `timeouts` block of the schema.
func tioneStartTrainingTaskTimeoutsType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{"invoke": tftypes.String}}
}

// tioneStartTrainingTaskConfigType mirrors EVERY attribute and block of the schema.
func tioneStartTrainingTaskConfigType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"id":            tftypes.String,
		"ti_project_id": tftypes.String,
		"timeouts":      tioneStartTrainingTaskTimeoutsType(),
	}}
}

// buildTioneStartTrainingTaskConfig builds the raw config: a nil value leaves
// the attribute unset, a nil invoke leaves the timeouts block null.
func buildTioneStartTrainingTaskConfig(id *string, tiProjectId *string, invoke *string) tftypes.Value {
	timeouts := tftypes.NewValue(tioneStartTrainingTaskTimeoutsType(), nil)
	if invoke != nil {
		timeouts = tftypes.NewValue(tioneStartTrainingTaskTimeoutsType(), map[string]tftypes.Value{
			"invoke": tftypes.NewValue(tftypes.String, *invoke),
		})
	}

	var idValue interface{}
	if id != nil {
		idValue = *id
	}
	var tiProjectIdValue interface{}
	if tiProjectId != nil {
		tiProjectIdValue = *tiProjectId
	}

	return tftypes.NewValue(tioneStartTrainingTaskConfigType(), map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, idValue),
		"ti_project_id": tftypes.NewValue(tftypes.String, tiProjectIdValue),
		"timeouts":      timeouts,
	})
}

// patchTioneStartTrainingTaskSdkClient stubs the versioned client accessor
// and returns the mock SDK client whose methods the test patches next.
func patchTioneStartTrainingTaskSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// tioneStartTrainingTaskStatusProbe records how the async status API was polled.
type tioneStartTrainingTaskStatusProbe struct {
	calls           int
	lastTaskId      string
	lastTiProjectId string
}

// stubTioneStartTrainingTaskStatus stubs DescribeTrainingTask with a fixed
// status and returns a probe. The polling API is stubbed to answer the
// terminal status on the very first call so the wait finishes at once.
func stubTioneStartTrainingTaskStatus(patches *gomonkey.Patches, tioneClient *tionev20211111.Client, status string) *tioneStartTrainingTaskStatusProbe {
	probe := &tioneStartTrainingTaskStatusProbe{}
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		probe.calls++
		if req.Id != nil {
			probe.lastTaskId = *req.Id
		}
		if req.TiProjectId != nil {
			probe.lastTiProjectId = *req.TiProjectId
		}

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: &tionev20211111.TrainingTaskDetail{
				Id:     req.Id,
				Status: tioneStartTrainingTaskStr(status),
			},
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	return probe
}

// tioneStartTrainingTaskStr is the pointer helper for stub values.
func tioneStartTrainingTaskStr(v string) *string { return &v }

// tioneStartTrainingTaskTestContext wires the action to a configured client.
type tioneStartTrainingTaskTestContext struct {
	action action.Action
	schema schema.Schema
	client *connectivity.TencentCloudClient
}

func newTioneStartTrainingTaskTestContext(t *testing.T) *tioneStartTrainingTaskTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	act := svtione.NewTioneStartTrainingTask()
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

	return &tioneStartTrainingTaskTestContext{action: act, schema: schemaResp.Schema, client: client}
}

// invoke runs the action against the given raw config.
func (c *tioneStartTrainingTaskTestContext) invoke(raw tftypes.Value) *action.InvokeResponse {
	var resp action.InvokeResponse
	c.action.Invoke(context.Background(), action.InvokeRequest{Config: tfsdk.Config{Schema: c.schema, Raw: raw}}, &resp)

	return &resp
}

// TestTioneStartTrainingTaskMetadataAndSchema verifies the type name and the
// action-specific schema shape: Required input, no id, timeouts in Blocks.
func TestTioneStartTrainingTaskMetadataAndSchema(t *testing.T) {
	ctx := newTioneStartTrainingTaskTestContext(t)

	var metaResp action.MetadataResponse
	ctx.action.Metadata(context.Background(), action.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "tencentcloud_tione_start_training_task" {
		t.Errorf("type name = %q, want tencentcloud_tione_start_training_task", metaResp.TypeName)
	}

	idAttr, ok := ctx.schema.Attributes["id"].(schema.StringAttribute)
	if !ok || !idAttr.Required {
		t.Errorf("id must be a Required string attribute")
	}
	tiProjectIdAttr, ok := ctx.schema.Attributes["ti_project_id"].(schema.StringAttribute)
	if !ok || !tiProjectIdAttr.Optional || tiProjectIdAttr.Required {
		t.Errorf("ti_project_id must be an Optional string attribute")
	}
	if _, ok := ctx.schema.Blocks["timeouts"]; !ok {
		t.Error("the timeouts block must live in Blocks")
	}
}

// TestTioneStartTrainingTaskInvokeSuccess verifies the input reaches the API
// request and the async task status is waited on.
func TestTioneStartTrainingTaskInvokeSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	var captured *tionev20211111.StartTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(req *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		captured = req

		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	probe := stubTioneStartTrainingTaskStatus(patches, tioneClient, "RUNNING")

	resp := ctx.invoke(buildTioneStartTrainingTaskConfig(
		tioneStartTrainingTaskStr(tioneStartTrainingTaskTestId),
		tioneStartTrainingTaskStr(tioneStartTrainingTaskTestTiProjectId),
		tioneStartTrainingTaskStr(tioneStartTrainingTaskTestInvokeTmo),
	))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke failed: %v", resp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("StartTrainingTask request is nil")
	}
	if captured.Id == nil || *captured.Id != tioneStartTrainingTaskTestId {
		t.Errorf("request id = %v, want %q", captured.Id, tioneStartTrainingTaskTestId)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneStartTrainingTaskTestTiProjectId {
		t.Errorf("request ti_project_id = %v, want %q", captured.TiProjectId, tioneStartTrainingTaskTestTiProjectId)
	}
	if probe.calls < 1 {
		t.Errorf("DescribeTrainingTask was called %d time(s), want the async wait to poll it", probe.calls)
	}
	if probe.lastTaskId != tioneStartTrainingTaskTestId {
		t.Errorf("status poll id = %q, want %q", probe.lastTaskId, tioneStartTrainingTaskTestId)
	}
	if probe.lastTiProjectId != tioneStartTrainingTaskTestTiProjectId {
		t.Errorf("status poll ti_project_id = %q, want %q", probe.lastTiProjectId, tioneStartTrainingTaskTestTiProjectId)
	}
}

// TestTioneStartTrainingTaskInvokeMissingId verifies a missing required input
// fails before any API is called.
func TestTioneStartTrainingTaskInvokeMissingId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)

	called := false
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(req *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		called = true

		return nil, fmt.Errorf("must not be called")
	})

	resp := ctx.invoke(buildTioneStartTrainingTaskConfig(nil, nil, nil))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail without id")
	}
	if called {
		t.Error("no API may be called when the required input is missing")
	}
}

// TestTioneStartTrainingTaskInvokeApiError verifies an API failure surfaces as
// an error diagnostic.
func TestTioneStartTrainingTaskInvokeApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(req *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		return nil, fmt.Errorf("start failed")
	})

	resp := ctx.invoke(buildTioneStartTrainingTaskConfig(
		tioneStartTrainingTaskStr(tioneStartTrainingTaskTestId),
		nil,
		nil,
	))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail on an API error")
	}
}

// TestTioneStartTrainingTaskInvokeWaitFailedStatus verifies a task that ends
// in a terminal failure status ends the action with an error diagnostic.
func TestTioneStartTrainingTaskInvokeWaitFailedStatus(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(req *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	stubTioneStartTrainingTaskStatus(patches, tioneClient, "FAILED")

	resp := ctx.invoke(buildTioneStartTrainingTaskConfig(
		tioneStartTrainingTaskStr(tioneStartTrainingTaskTestId),
		nil,
		tioneStartTrainingTaskStr(tioneStartTrainingTaskTestInvokeTmo),
	))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail when the task reaches a terminal failure status")
	}
}

// TestTioneStartTrainingTaskInvokeWaitTimeout verifies a task that never
// reaches its terminal state ends the action with an error once the short
// user timeout elapses — this exercises the `timeouts` block end to end.
func TestTioneStartTrainingTaskInvokeWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStartTrainingTaskTestContext(t)
	tioneClient := patchTioneStartTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "StartTrainingTask", func(req *tionev20211111.StartTrainingTaskRequest) (*tionev20211111.StartTrainingTaskResponse, error) {
		return &tionev20211111.StartTrainingTaskResponse{Response: &tionev20211111.StartTrainingTaskResponseParams{
			RequestId: tioneStartTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	// SUBMITTING never settles: the only stub allowed to never report a
	// terminal state; the 5s user timeout ends the wait.
	stubTioneStartTrainingTaskStatus(patches, tioneClient, "SUBMITTING")

	resp := ctx.invoke(buildTioneStartTrainingTaskConfig(
		tioneStartTrainingTaskStr(tioneStartTrainingTaskTestId),
		nil,
		tioneStartTrainingTaskStr(tioneStartTrainingTaskTestInvokeTmo),
	))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail when the task never reaches its terminal state")
	}
}
