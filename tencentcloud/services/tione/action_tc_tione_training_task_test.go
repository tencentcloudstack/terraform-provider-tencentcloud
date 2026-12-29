package tione_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/action"
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

const (
	tioneTrainingTaskActionTestId          = "train-12345"
	tioneTrainingTaskActionTestTiProjectId = "tf-example-project"
	// tioneTrainingTaskActionTestInvokeTimeout is the second-scale user
	// timeout for every case that reaches the wait path: the test verifies
	// the path is REACHED and never hard-waits the minute-scale default.
	tioneTrainingTaskActionTestInvokeTimeout = "5s"
)

// tioneTrainingTaskActionTimeoutsType mirrors the `timeouts` block of the
// action schema.
func tioneTrainingTaskActionTimeoutsType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{"invoke": tftypes.String}}
}

// tioneTrainingTaskActionConfigType mirrors EVERY attribute and block of the
// action schema.
func tioneTrainingTaskActionConfigType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"id":            tftypes.String,
		"ti_project_id": tftypes.String,
		"timeouts":      tioneTrainingTaskActionTimeoutsType(),
	}}
}

// buildTioneTrainingTaskActionConfig builds the raw config: a nil id or
// tiProjectId leaves the attribute null, a nil invoke leaves the timeouts
// block null.
func buildTioneTrainingTaskActionConfig(trainingTaskId *string, tiProjectId *string, invoke *string) tftypes.Value {
	timeouts := tftypes.NewValue(tioneTrainingTaskActionTimeoutsType(), nil)
	if invoke != nil {
		timeouts = tftypes.NewValue(tioneTrainingTaskActionTimeoutsType(), map[string]tftypes.Value{
			"invoke": tftypes.NewValue(tftypes.String, *invoke),
		})
	}

	var id interface{}
	if trainingTaskId != nil {
		id = *trainingTaskId
	}

	var projectId interface{}
	if tiProjectId != nil {
		projectId = *tiProjectId
	}

	return tftypes.NewValue(tioneTrainingTaskActionConfigType(), map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, id),
		"ti_project_id": tftypes.NewValue(tftypes.String, projectId),
		"timeouts":      timeouts,
	})
}

// tioneTrainingTaskActionTestContext wires the action to a configured client.
type tioneTrainingTaskActionTestContext struct {
	action action.Action
	schema actionschema.Schema
	client *connectivity.TencentCloudClient
}

func newTioneTrainingTaskActionTestContext(t *testing.T) *tioneTrainingTaskActionTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	act := svtione.NewTioneTrainingTask()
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

	return &tioneTrainingTaskActionTestContext{action: act, schema: schemaResp.Schema, client: client}
}

// invoke runs the action against the given raw config.
func (c *tioneTrainingTaskActionTestContext) invoke(raw tftypes.Value) *action.InvokeResponse {
	var resp action.InvokeResponse
	c.action.Invoke(context.Background(), action.InvokeRequest{Config: tfsdk.Config{Schema: c.schema, Raw: raw}}, &resp)

	return &resp
}

// patchTioneTrainingTaskActionSdkClient stubs the versioned client accessor
// and returns the mock SDK client whose methods the test patches next (the
// two-level mode; the service methods themselves are never patched).
func patchTioneTrainingTaskActionSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// tioneTrainingTaskActionDescribeProbe records how the async status API was
// polled.
type tioneTrainingTaskActionDescribeProbe struct {
	calls          int
	lastTrainingId string
	lastProjectId  string
}

// stubTioneTrainingTaskActionDescribe stubs DescribeTrainingTask with a fixed
// status and returns a probe. The wait polls this API; a terminal status is
// returned on the first call so the wait finishes at once.
func stubTioneTrainingTaskActionDescribe(patches *gomonkey.Patches, tioneClient *tionev20211111.Client, status string) *tioneTrainingTaskActionDescribeProbe {
	probe := &tioneTrainingTaskActionDescribeProbe{}
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		probe.calls++
		if req.Id != nil {
			probe.lastTrainingId = *req.Id
		}
		if req.TiProjectId != nil {
			probe.lastProjectId = *req.TiProjectId
		}

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: &tionev20211111.TrainingTaskDetail{
				Id:     req.Id,
				Status: tioneTrainingTaskStr(status),
			},
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	return probe
}

// TestTioneTrainingTaskActionMetadataAndSchema verifies the type name and the
// action-specific schema shape: Required input, no id attribute, timeouts in
// Blocks.
func TestTioneTrainingTaskActionMetadataAndSchema(t *testing.T) {
	ctx := newTioneTrainingTaskActionTestContext(t)

	var metaResp action.MetadataResponse
	ctx.action.Metadata(context.Background(), action.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "tencentcloud_tione_training_task" {
		t.Errorf("type name = %q, want tencentcloud_tione_training_task", metaResp.TypeName)
	}

	id, ok := ctx.schema.Attributes["id"].(actionschema.StringAttribute)
	if !ok || !id.Required {
		t.Errorf("id must be a Required string attribute")
	}
	tiProjectId, ok := ctx.schema.Attributes["ti_project_id"].(actionschema.StringAttribute)
	if !ok || !tiProjectId.Optional || tiProjectId.Required {
		t.Errorf("ti_project_id must be an Optional string attribute")
	}
	if len(ctx.schema.Attributes) != 2 {
		t.Errorf("action schema must hold only the input attributes, got %d", len(ctx.schema.Attributes))
	}
	if _, ok := ctx.schema.Blocks["timeouts"]; !ok {
		t.Error("the timeouts block must live in Blocks")
	}
}

// TestTioneTrainingTaskActionInvokeSuccess verifies the input reaches the API
// request and the async stop is waited on.
func TestTioneTrainingTaskActionInvokeSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskActionTestContext(t)
	tioneClient := patchTioneTrainingTaskActionSdkClient(patches, ctx.client)

	var captured *tionev20211111.StopTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		captured = request

		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	probe := stubTioneTrainingTaskActionDescribe(patches, tioneClient, "STOPPED")

	resp := ctx.invoke(buildTioneTrainingTaskActionConfig(
		tioneTrainingTaskStr(tioneTrainingTaskActionTestId),
		tioneTrainingTaskStr(tioneTrainingTaskActionTestTiProjectId),
		tioneTrainingTaskStr(tioneTrainingTaskActionTestInvokeTimeout),
	))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke failed: %v", resp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("StopTrainingTask request is nil")
	}
	if captured.Id == nil || *captured.Id != tioneTrainingTaskActionTestId {
		t.Errorf("request id = %v, want %q", captured.Id, tioneTrainingTaskActionTestId)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneTrainingTaskActionTestTiProjectId {
		t.Errorf("request ti_project_id = %v, want %q", captured.TiProjectId, tioneTrainingTaskActionTestTiProjectId)
	}
	if probe.calls < 1 {
		t.Errorf("DescribeTrainingTask was called %d time(s), want the async wait to poll it", probe.calls)
	}
	if probe.lastTrainingId != tioneTrainingTaskActionTestId {
		t.Errorf("status poll id = %q, want %q", probe.lastTrainingId, tioneTrainingTaskActionTestId)
	}
	if probe.lastProjectId != tioneTrainingTaskActionTestTiProjectId {
		t.Errorf("status poll ti_project_id = %q, want %q", probe.lastProjectId, tioneTrainingTaskActionTestTiProjectId)
	}
}

// TestTioneTrainingTaskActionInvokeMissingId verifies a missing required
// input fails before any API is called.
func TestTioneTrainingTaskActionInvokeMissingId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskActionTestContext(t)
	tioneClient := patchTioneTrainingTaskActionSdkClient(patches, ctx.client)

	called := false
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		called = true

		return nil, fmt.Errorf("must not be called")
	})

	resp := ctx.invoke(buildTioneTrainingTaskActionConfig(nil, nil, nil))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail without id")
	}
	if called {
		t.Error("no API may be called when the required input is missing")
	}
}

// TestTioneTrainingTaskActionInvokeApiError verifies an API failure surfaces
// as an error diagnostic and no wait follows.
func TestTioneTrainingTaskActionInvokeApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskActionTestContext(t)
	tioneClient := patchTioneTrainingTaskActionSdkClient(patches, ctx.client)

	describeCalled := false
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		return nil, fmt.Errorf("stop failed")
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(req *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		describeCalled = true

		return nil, fmt.Errorf("must not be called")
	})

	resp := ctx.invoke(buildTioneTrainingTaskActionConfig(
		tioneTrainingTaskStr(tioneTrainingTaskActionTestId),
		nil,
		tioneTrainingTaskStr(tioneTrainingTaskActionTestInvokeTimeout),
	))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail on an API error")
	}
	if describeCalled {
		t.Error("the wait must not poll when StopTrainingTask failed")
	}
}

// TestTioneTrainingTaskActionInvokeWaitTimeout verifies a task that never
// reaches its terminal state ends the action with an error once the short
// user timeout elapses - this exercises the `timeouts` block end to end.
func TestTioneTrainingTaskActionInvokeWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskActionTestContext(t)
	tioneClient := patchTioneTrainingTaskActionSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	// STOPPING never settles: the only stub allowed to never report a
	// terminal state; the 5s user timeout ends the wait.
	stubTioneTrainingTaskActionDescribe(patches, tioneClient, "STOPPING")

	resp := ctx.invoke(buildTioneTrainingTaskActionConfig(
		tioneTrainingTaskStr(tioneTrainingTaskActionTestId),
		nil,
		tioneTrainingTaskStr(tioneTrainingTaskActionTestInvokeTimeout),
	))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail when the task never reaches its terminal state")
	}
}

// TestTioneTrainingTaskActionInvokeWaitFailedStatus verifies a task that
// settles on a failure status ends the action with an error.
func TestTioneTrainingTaskActionInvokeWaitFailedStatus(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneTrainingTaskActionTestContext(t)
	tioneClient := patchTioneTrainingTaskActionSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	stubTioneTrainingTaskActionDescribe(patches, tioneClient, "FAILED")

	resp := ctx.invoke(buildTioneTrainingTaskActionConfig(
		tioneTrainingTaskStr(tioneTrainingTaskActionTestId),
		nil,
		tioneTrainingTaskStr(tioneTrainingTaskActionTestInvokeTimeout),
	))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail when the task settles on FAILED")
	}
}
