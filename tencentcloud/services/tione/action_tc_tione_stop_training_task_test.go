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
	tioneStopTrainingTaskTestTrainingTaskId = "train-23091792777383936"
	tioneStopTrainingTaskTestTiProjectId    = "tf-example-project"
	// Second-scale user timeout for every case that reaches the wait path.
	tioneStopTrainingTaskTestInvokeTimeout = "5s"
)

// tioneStopTrainingTaskTimeoutsType mirrors the `timeouts` block of the schema.
func tioneStopTrainingTaskTimeoutsType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{"invoke": tftypes.String}}
}

// tioneStopTrainingTaskConfigType mirrors EVERY attribute and block of the
// schema.
func tioneStopTrainingTaskConfigType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"id":            tftypes.String,
		"ti_project_id": tftypes.String,
		"timeouts":      tioneStopTrainingTaskTimeoutsType(),
	}}
}

// buildTioneStopTrainingTaskConfig builds the raw config: a nil value leaves
// the attribute unset, a nil invoke leaves the timeouts block null.
func buildTioneStopTrainingTaskConfig(id *string, tiProjectId *string, invoke *string) tftypes.Value {
	timeouts := tftypes.NewValue(tioneStopTrainingTaskTimeoutsType(), nil)
	if invoke != nil {
		timeouts = tftypes.NewValue(tioneStopTrainingTaskTimeoutsType(), map[string]tftypes.Value{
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

	return tftypes.NewValue(tioneStopTrainingTaskConfigType(), map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, idValue),
		"ti_project_id": tftypes.NewValue(tftypes.String, tiProjectIdValue),
		"timeouts":      timeouts,
	})
}

// patchTioneStopTrainingTaskSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchTioneStopTrainingTaskSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// tioneStopTrainingTaskDescribeProbe records how the async status API was
// polled.
type tioneStopTrainingTaskDescribeProbe struct {
	calls      int
	lastTaskId string
}

// stubTioneStopTrainingTaskDescribe stubs DescribeTrainingTask with a fixed
// status and returns a probe. A success case asserts on the probe: without
// that assertion an Invoke that skips the wait entirely would still pass.
func stubTioneStopTrainingTaskDescribe(patches *gomonkey.Patches, tioneClient *tionev20211111.Client, status string) *tioneStopTrainingTaskDescribeProbe {
	probe := &tioneStopTrainingTaskDescribeProbe{}
	patches.ApplyMethodFunc(tioneClient, "DescribeTrainingTask", func(request *tionev20211111.DescribeTrainingTaskRequest) (*tionev20211111.DescribeTrainingTaskResponse, error) {
		probe.calls++
		if request.Id != nil {
			probe.lastTaskId = *request.Id
		}

		return &tionev20211111.DescribeTrainingTaskResponse{Response: &tionev20211111.DescribeTrainingTaskResponseParams{
			TrainingTaskDetail: &tionev20211111.TrainingTaskDetail{
				Id:     request.Id,
				Status: tioneTrainingTaskStr(status),
			},
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})

	return probe
}

// tioneStopTrainingTaskTestContext wires the action to a configured client.
type tioneStopTrainingTaskTestContext struct {
	action action.Action
	schema schema.Schema
	client *connectivity.TencentCloudClient
}

func newTioneStopTrainingTaskTestContext(t *testing.T) *tioneStopTrainingTaskTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	act := svtione.NewTioneStopTrainingTask()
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

	return &tioneStopTrainingTaskTestContext{action: act, schema: schemaResp.Schema, client: client}
}

// invoke runs the action against the given raw config.
func (c *tioneStopTrainingTaskTestContext) invoke(raw tftypes.Value) *action.InvokeResponse {
	var resp action.InvokeResponse
	c.action.Invoke(context.Background(), action.InvokeRequest{Config: tfsdk.Config{Schema: c.schema, Raw: raw}}, &resp)

	return &resp
}

// TestTioneStopTrainingTaskMetadataAndSchema verifies the type name and the
// action-specific schema shape: Required input, no timeouts confusion, and
// timeouts declared in Blocks.
func TestTioneStopTrainingTaskMetadataAndSchema(t *testing.T) {
	ctx := newTioneStopTrainingTaskTestContext(t)

	var metaResp action.MetadataResponse
	ctx.action.Metadata(context.Background(), action.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "tencentcloud_tione_stop_training_task" {
		t.Errorf("type name = %q, want tencentcloud_tione_stop_training_task", metaResp.TypeName)
	}

	id, ok := ctx.schema.Attributes["id"].(schema.StringAttribute)
	if !ok || !id.Required {
		t.Errorf("id must be a Required string attribute")
	}
	tiProjectId, ok := ctx.schema.Attributes["ti_project_id"].(schema.StringAttribute)
	if !ok || !tiProjectId.Optional || tiProjectId.Required {
		t.Errorf("ti_project_id must be an Optional string attribute")
	}
	if len(ctx.schema.Attributes) != 2 {
		t.Errorf("schema must declare only the input attributes, got %d", len(ctx.schema.Attributes))
	}
	if _, ok := ctx.schema.Blocks["timeouts"]; !ok {
		t.Error("the timeouts block must live in Blocks")
	}
}

// TestTioneStopTrainingTaskInvokeSuccess verifies the input reaches the API
// request and the async task stop is waited on.
func TestTioneStopTrainingTaskInvokeSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStopTrainingTaskTestContext(t)
	tioneClient := patchTioneStopTrainingTaskSdkClient(patches, ctx.client)

	var captured *tionev20211111.StopTrainingTaskRequest
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		captured = request

		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	probe := stubTioneStopTrainingTaskDescribe(patches, tioneClient, "STOPPED")

	resp := ctx.invoke(buildTioneStopTrainingTaskConfig(
		tioneTrainingTaskStr(tioneStopTrainingTaskTestTrainingTaskId),
		tioneTrainingTaskStr(tioneStopTrainingTaskTestTiProjectId),
		tioneTrainingTaskStr(tioneStopTrainingTaskTestInvokeTimeout),
	))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke failed: %v", resp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("StopTrainingTask request is nil")
	}
	if captured.Id == nil || *captured.Id != tioneStopTrainingTaskTestTrainingTaskId {
		t.Errorf("request id = %v, want %q", captured.Id, tioneStopTrainingTaskTestTrainingTaskId)
	}
	if captured.TiProjectId == nil || *captured.TiProjectId != tioneStopTrainingTaskTestTiProjectId {
		t.Errorf("request ti_project_id = %v, want %q", captured.TiProjectId, tioneStopTrainingTaskTestTiProjectId)
	}
	if probe.calls < 1 {
		t.Errorf("DescribeTrainingTask was called %d time(s), want the async wait to poll it", probe.calls)
	}
	if probe.lastTaskId != tioneStopTrainingTaskTestTrainingTaskId {
		t.Errorf("status poll id = %q, want %q", probe.lastTaskId, tioneStopTrainingTaskTestTrainingTaskId)
	}
}

// TestTioneStopTrainingTaskInvokeMissingId verifies a missing required input
// fails before any API is called.
func TestTioneStopTrainingTaskInvokeMissingId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStopTrainingTaskTestContext(t)
	tioneClient := patchTioneStopTrainingTaskSdkClient(patches, ctx.client)

	called := false
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		called = true

		return nil, fmt.Errorf("must not be called")
	})

	resp := ctx.invoke(buildTioneStopTrainingTaskConfig(nil, nil, nil))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail without id")
	}
	if called {
		t.Error("no API may be called when the required input is missing")
	}
}

// TestTioneStopTrainingTaskInvokeApiError verifies an API failure surfaces as
// an error diagnostic.
func TestTioneStopTrainingTaskInvokeApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStopTrainingTaskTestContext(t)
	tioneClient := patchTioneStopTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		return nil, fmt.Errorf("stop failed")
	})

	resp := ctx.invoke(buildTioneStopTrainingTaskConfig(
		tioneTrainingTaskStr(tioneStopTrainingTaskTestTrainingTaskId),
		nil,
		nil,
	))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail on an API error")
	}
}

// TestTioneStopTrainingTaskInvokeWaitTimeout verifies a task that never
// reaches its terminal state ends the action with an error once the short user
// timeout elapses — this exercises the `timeouts` block end to end.
func TestTioneStopTrainingTaskInvokeWaitTimeout(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneStopTrainingTaskTestContext(t)
	tioneClient := patchTioneStopTrainingTaskSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "StopTrainingTask", func(request *tionev20211111.StopTrainingTaskRequest) (*tionev20211111.StopTrainingTaskResponse, error) {
		return &tionev20211111.StopTrainingTaskResponse{Response: &tionev20211111.StopTrainingTaskResponseParams{
			RequestId: tioneTrainingTaskStr("fake-request-id"),
		}}, nil
	})
	// STOPPING never settles: the only stub allowed to never report a terminal
	// state; the 5s user timeout ends the wait.
	stubTioneStopTrainingTaskDescribe(patches, tioneClient, "STOPPING")

	resp := ctx.invoke(buildTioneStopTrainingTaskConfig(
		tioneTrainingTaskStr(tioneStopTrainingTaskTestTrainingTaskId),
		nil,
		tioneTrainingTaskStr(tioneStopTrainingTaskTestInvokeTimeout),
	))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Invoke should fail when the task never reaches its terminal state")
	}
}
