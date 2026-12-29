package cetcd_test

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
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	tftypes "github.com/hashicorp/terraform-plugin-go/tftypes"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcetcd "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cetcd"
)

const (
	cetcdSnapshotPolicyTestInstanceId  = "etcd-abcd1234"
	cetcdSnapshotPolicyTestName        = "tf-example-snapshot-policy"
	cetcdSnapshotPolicyTestId          = cetcdSnapshotPolicyTestInstanceId + "#" + cetcdSnapshotPolicyTestName
	cetcdSnapshotPolicyTestInterval    = int64(86400)
	cetcdSnapshotPolicyTestMaxCount    = int64(7)
	cetcdSnapshotPolicyTestUser        = "tf-example-user"
	cetcdSnapshotPolicyTestPassword    = "tf-example-password"
	cetcdSnapshotPolicyTestBucketName  = "tf-example-bucket-1250000000"
	cetcdSnapshotPolicyTestDriftBucket = "tf-example-drift-bucket-1250000000"
	cetcdSnapshotPolicyTestCloudUser   = "cloud-side-user"
)

func cetcdSnapshotPolicyStr(v string) *string { return &v }

func cetcdSnapshotPolicyInt64(v int64) *int64 { return &v }

// cetcdSnapshotPolicyTestItem builds the DescribeEtcdSnapshotPolicies
// response item.
func cetcdSnapshotPolicyTestItem() *cetcdv20220325.EtcdSnapshotPolicy {
	return &cetcdv20220325.EtcdSnapshotPolicy{
		Name: cetcdSnapshotPolicyStr(cetcdSnapshotPolicyTestName),
		BackupSettings: &cetcdv20220325.EtcdBackupSettings{
			BackupInterval: cetcdSnapshotPolicyInt64(cetcdSnapshotPolicyTestInterval),
			MaxBackupCount: cetcdSnapshotPolicyInt64(cetcdSnapshotPolicyTestMaxCount),
			User:           cetcdSnapshotPolicyStr(cetcdSnapshotPolicyTestUser),
			Password:       cetcdSnapshotPolicyStr(cetcdSnapshotPolicyTestPassword),
			CosBucketName:  cetcdSnapshotPolicyStr(cetcdSnapshotPolicyTestBucketName),
		},
	}
}

// cetcdSnapshotPolicyTestBackupSettings builds the backup_settings object
// from the given leaf values.
func cetcdSnapshotPolicyTestBackupSettings(interval, maxCount types.Int64, user, password, bucket types.String) types.Object {
	return types.ObjectValueMust(svcetcd.CetcdEtcdSnapshotPolicyBackupSettingsAttrTypes(), map[string]attr.Value{
		"backup_interval":  interval,
		"max_backup_count": maxCount,
		"user":             user,
		"password":         password,
		"cos_bucket_name":  bucket,
	})
}

// cetcdSnapshotPolicyTestModel builds the terraform model used for
// plan/state. Every attribute carries an explicit typed value.
func cetcdSnapshotPolicyTestModel() svcetcd.CetcdEtcdSnapshotPolicyResourceModel {
	return svcetcd.CetcdEtcdSnapshotPolicyResourceModel{
		Id:                 types.StringValue(cetcdSnapshotPolicyTestId),
		InstanceId:         types.StringValue(cetcdSnapshotPolicyTestInstanceId),
		SnapshotPolicyName: types.StringValue(cetcdSnapshotPolicyTestName),
		BackupSettings: cetcdSnapshotPolicyTestBackupSettings(
			types.Int64Value(cetcdSnapshotPolicyTestInterval),
			types.Int64Value(cetcdSnapshotPolicyTestMaxCount),
			types.StringValue(cetcdSnapshotPolicyTestUser),
			types.StringValue(cetcdSnapshotPolicyTestPassword),
			types.StringValue(cetcdSnapshotPolicyTestBucketName),
		),
	}
}

// cetcdSnapshotPolicyTestUnknownComputed marks the Optional+Computed leaves
// the framework plans as unknown when they are omitted from the
// configuration: the apply path must resolve them from the read-back.
func cetcdSnapshotPolicyTestUnknownComputed(m svcetcd.CetcdEtcdSnapshotPolicyResourceModel) svcetcd.CetcdEtcdSnapshotPolicyResourceModel {
	m.BackupSettings = cetcdSnapshotPolicyTestBackupSettings(
		types.Int64Value(cetcdSnapshotPolicyTestInterval),
		types.Int64Value(cetcdSnapshotPolicyTestMaxCount),
		types.StringUnknown(),
		types.StringUnknown(),
		types.StringUnknown(),
	)

	return m
}

// cetcdSnapshotPolicyTestBackupSettingsModel decodes the backup_settings
// object of a model for leaf assertions.
func cetcdSnapshotPolicyTestBackupSettingsModel(t *testing.T, m svcetcd.CetcdEtcdSnapshotPolicyResourceModel) svcetcd.CetcdEtcdSnapshotPolicyBackupSettingsModel {
	t.Helper()

	var settings svcetcd.CetcdEtcdSnapshotPolicyBackupSettingsModel
	if diags := m.BackupSettings.As(context.Background(), &settings, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("backup_settings: %v", diags.Errors())
	}

	return settings
}

// patchCetcdSnapshotPolicySdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next.
func patchCetcdSnapshotPolicySdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cetcdv20220325.Client {
	cetcdClient := &cetcdv20220325.Client{}
	patches.ApplyMethodReturn(client, "UseCetcdV20220325Client", cetcdClient)

	return cetcdClient
}

// stubCetcdSnapshotPolicyDescribe stubs the describe API with the given
// policy list.
func stubCetcdSnapshotPolicyDescribe(patches *gomonkey.Patches, cetcdClient *cetcdv20220325.Client, items []*cetcdv20220325.EtcdSnapshotPolicy) {
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshotPolicies", func(req *cetcdv20220325.DescribeEtcdSnapshotPoliciesRequest) (*cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse, error) {
		return &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse{Response: &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponseParams{
			SnapshotPolicies: items,
			RequestId:        cetcdSnapshotPolicyStr("fake-request-id"),
		}}, nil
	})
}

// cetcdSnapshotPolicyTestContext wires the resource to a configured client;
// the SDK client methods are stubbed per test case.
type cetcdSnapshotPolicyTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCetcdSnapshotPolicyTestContext(t *testing.T) *cetcdSnapshotPolicyTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svcetcd.NewCetcdEtcdSnapshotPolicyResource()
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

	return &cetcdSnapshotPolicyTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *cetcdSnapshotPolicyTestContext) plan(t *testing.T, m svcetcd.CetcdEtcdSnapshotPolicyResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cetcdSnapshotPolicyTestContext) state(t *testing.T, m svcetcd.CetcdEtcdSnapshotPolicyResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestCetcdEtcdSnapshotPolicyMetadata verifies the type name matches the
// registry key.
func TestCetcdEtcdSnapshotPolicyMetadata(t *testing.T) {
	ctx := newCetcdSnapshotPolicyTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_cetcd_etcd_snapshot_policy" {
		t.Errorf("type name = %q, want tencentcloud_cetcd_etcd_snapshot_policy", metadataResp.TypeName)
	}
}

// TestCetcdEtcdSnapshotPolicyCreateSuccess verifies that Create sends every
// request field, builds the composite id and resolves the unknown
// Optional+Computed leaves from the read-back.
func TestCetcdEtcdSnapshotPolicyCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdSnapshotPolicyTestContext(t)
	cetcdClient := patchCetcdSnapshotPolicySdkClient(patches, ctx.client)

	var captured *cetcdv20220325.CreateEtcdSnapshotPolicyRequest
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdSnapshotPolicy", func(req *cetcdv20220325.CreateEtcdSnapshotPolicyRequest) (*cetcdv20220325.CreateEtcdSnapshotPolicyResponse, error) {
		captured = req

		return &cetcdv20220325.CreateEtcdSnapshotPolicyResponse{Response: &cetcdv20220325.CreateEtcdSnapshotPolicyResponseParams{
			RequestId: cetcdSnapshotPolicyStr("fake-request-id"),
		}}, nil
	})
	var gotInstanceId string
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshotPolicies", func(req *cetcdv20220325.DescribeEtcdSnapshotPoliciesRequest) (*cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse, error) {
		gotInstanceId = *req.InstanceId

		return &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse{Response: &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponseParams{
			SnapshotPolicies: []*cetcdv20220325.EtcdSnapshotPolicy{cetcdSnapshotPolicyTestItem()},
			RequestId:        cetcdSnapshotPolicyStr("fake-request-id"),
		}}, nil
	})

	model := cetcdSnapshotPolicyTestUnknownComputed(cetcdSnapshotPolicyTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateEtcdSnapshotPolicy request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != cetcdSnapshotPolicyTestInstanceId {
		t.Errorf("create request instance_id = %v, want %q", captured.InstanceId, cetcdSnapshotPolicyTestInstanceId)
	}
	if captured.SnapshotPolicyName == nil || *captured.SnapshotPolicyName != cetcdSnapshotPolicyTestName {
		t.Errorf("create request snapshot_policy_name = %v, want %q", captured.SnapshotPolicyName, cetcdSnapshotPolicyTestName)
	}
	if captured.BackupSettings == nil {
		t.Fatal("create request backup_settings is nil")
	}
	if captured.BackupSettings.BackupInterval == nil || *captured.BackupSettings.BackupInterval != cetcdSnapshotPolicyTestInterval {
		t.Errorf("create request backup_interval = %v, want %d", captured.BackupSettings.BackupInterval, cetcdSnapshotPolicyTestInterval)
	}
	if captured.BackupSettings.MaxBackupCount == nil || *captured.BackupSettings.MaxBackupCount != cetcdSnapshotPolicyTestMaxCount {
		t.Errorf("create request max_backup_count = %v, want %d", captured.BackupSettings.MaxBackupCount, cetcdSnapshotPolicyTestMaxCount)
	}
	// The omitted Optional+Computed leaves are unknown in the plan and must
	// not be sent.
	if captured.BackupSettings.User != nil || captured.BackupSettings.Password != nil || captured.BackupSettings.CosBucketName != nil {
		t.Errorf("create request optional leaves = %v/%v/%v, want all nil", captured.BackupSettings.User, captured.BackupSettings.Password, captured.BackupSettings.CosBucketName)
	}

	if gotInstanceId != cetcdSnapshotPolicyTestInstanceId {
		t.Errorf("DescribeEtcdSnapshotPolicies called with %q, want %q", gotInstanceId, cetcdSnapshotPolicyTestInstanceId)
	}

	var got svcetcd.CetcdEtcdSnapshotPolicyResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cetcdSnapshotPolicyTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cetcdSnapshotPolicyTestId)
	}

	settings := cetcdSnapshotPolicyTestBackupSettingsModel(t, got)
	if settings.User.ValueString() != cetcdSnapshotPolicyTestUser {
		t.Errorf("user = %q, want the cloud value %q (planned unknown)", settings.User.ValueString(), cetcdSnapshotPolicyTestUser)
	}
	if settings.Password.ValueString() != cetcdSnapshotPolicyTestPassword {
		t.Errorf("password = %q, want the cloud value %q (planned unknown)", settings.Password.ValueString(), cetcdSnapshotPolicyTestPassword)
	}
	if settings.CosBucketName.ValueString() != cetcdSnapshotPolicyTestBucketName {
		t.Errorf("cos_bucket_name = %q, want the cloud value %q (planned unknown)", settings.CosBucketName.ValueString(), cetcdSnapshotPolicyTestBucketName)
	}
}

// TestCetcdEtcdSnapshotPolicyCreateConfiguredLeavesKept verifies that
// KNOWN planned leaves stay verbatim even when the cloud echoes a different
// value: adopting it would fail the apply with "inconsistent result".
func TestCetcdEtcdSnapshotPolicyCreateConfiguredLeavesKept(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdSnapshotPolicyTestContext(t)
	cetcdClient := patchCetcdSnapshotPolicySdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdSnapshotPolicy", func(req *cetcdv20220325.CreateEtcdSnapshotPolicyRequest) (*cetcdv20220325.CreateEtcdSnapshotPolicyResponse, error) {
		return &cetcdv20220325.CreateEtcdSnapshotPolicyResponse{Response: &cetcdv20220325.CreateEtcdSnapshotPolicyResponseParams{
			RequestId: cetcdSnapshotPolicyStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshotPolicies", func(req *cetcdv20220325.DescribeEtcdSnapshotPoliciesRequest) (*cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse, error) {
		normalized := cetcdSnapshotPolicyTestItem()
		normalized.BackupSettings.User = cetcdSnapshotPolicyStr(cetcdSnapshotPolicyTestCloudUser)

		return &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse{Response: &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponseParams{
			SnapshotPolicies: []*cetcdv20220325.EtcdSnapshotPolicy{normalized},
			RequestId:        cetcdSnapshotPolicyStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cetcdSnapshotPolicyTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cetcdSnapshotPolicyTestModel())}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svcetcd.CetcdEtcdSnapshotPolicyResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	settings := cetcdSnapshotPolicyTestBackupSettingsModel(t, got)
	if settings.User.ValueString() != cetcdSnapshotPolicyTestUser {
		t.Errorf("user = %q, want the planned value %q (never the diverging cloud value)", settings.User.ValueString(), cetcdSnapshotPolicyTestUser)
	}
}

// TestCetcdEtcdSnapshotPolicyCreateApiError verifies API failures surface as
// errors.
func TestCetcdEtcdSnapshotPolicyCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdSnapshotPolicyTestContext(t)
	cetcdClient := patchCetcdSnapshotPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "CreateEtcdSnapshotPolicy", func(req *cetcdv20220325.CreateEtcdSnapshotPolicyRequest) (*cetcdv20220325.CreateEtcdSnapshotPolicyResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, cetcdSnapshotPolicyTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, cetcdSnapshotPolicyTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCetcdEtcdSnapshotPolicyReadSuccess verifies Read refreshes the
// configuration body from the cloud.
func TestCetcdEtcdSnapshotPolicyReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdSnapshotPolicyTestContext(t)
	cetcdClient := patchCetcdSnapshotPolicySdkClient(patches, ctx.client)

	var gotInstanceId string
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshotPolicies", func(req *cetcdv20220325.DescribeEtcdSnapshotPoliciesRequest) (*cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse, error) {
		gotInstanceId = *req.InstanceId

		return &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse{Response: &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponseParams{
			SnapshotPolicies: []*cetcdv20220325.EtcdSnapshotPolicy{cetcdSnapshotPolicyTestItem()},
			RequestId:        cetcdSnapshotPolicyStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cetcdSnapshotPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cetcdSnapshotPolicyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotInstanceId != cetcdSnapshotPolicyTestInstanceId {
		t.Errorf("DescribeEtcdSnapshotPolicies called with %q, want %q", gotInstanceId, cetcdSnapshotPolicyTestInstanceId)
	}

	var got svcetcd.CetcdEtcdSnapshotPolicyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cetcdSnapshotPolicyTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cetcdSnapshotPolicyTestId)
	}
	settings := cetcdSnapshotPolicyTestBackupSettingsModel(t, got)
	if settings.BackupInterval.ValueInt64() != cetcdSnapshotPolicyTestInterval {
		t.Errorf("backup_interval = %d, want %d", settings.BackupInterval.ValueInt64(), cetcdSnapshotPolicyTestInterval)
	}
}

// TestCetcdEtcdSnapshotPolicyReadDetectsDrift verifies the configuration
// body is refreshed from the cloud: the cloud answers a different bucket
// name and Read must record the cloud value.
func TestCetcdEtcdSnapshotPolicyReadDetectsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdSnapshotPolicyTestContext(t)
	cetcdClient := patchCetcdSnapshotPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshotPolicies", func(req *cetcdv20220325.DescribeEtcdSnapshotPoliciesRequest) (*cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse, error) {
		drifted := cetcdSnapshotPolicyTestItem()
		drifted.BackupSettings.CosBucketName = cetcdSnapshotPolicyStr(cetcdSnapshotPolicyTestDriftBucket)

		return &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse{Response: &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponseParams{
			SnapshotPolicies: []*cetcdv20220325.EtcdSnapshotPolicy{drifted},
			RequestId:        cetcdSnapshotPolicyStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cetcdSnapshotPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cetcdSnapshotPolicyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcetcd.CetcdEtcdSnapshotPolicyResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	settings := cetcdSnapshotPolicyTestBackupSettingsModel(t, got)
	if settings.CosBucketName.ValueString() != cetcdSnapshotPolicyTestDriftBucket {
		t.Errorf("cos_bucket_name = %q, want the cloud value %q", settings.CosBucketName.ValueString(), cetcdSnapshotPolicyTestDriftBucket)
	}
}

// TestCetcdEtcdSnapshotPolicyReadNotFound verifies that a describe list
// without the tracked policy drops the resource from state.
func TestCetcdEtcdSnapshotPolicyReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdSnapshotPolicyTestContext(t)
	cetcdClient := patchCetcdSnapshotPolicySdkClient(patches, ctx.client)
	stubCetcdSnapshotPolicyDescribe(patches, cetcdClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cetcdSnapshotPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cetcdSnapshotPolicyTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the snapshot policy is confirmed gone")
	}
}

// TestCetcdEtcdSnapshotPolicyReadApiError verifies a transport failure
// surfaces as an error diagnostic and keeps the resource in state.
func TestCetcdEtcdSnapshotPolicyReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdSnapshotPolicyTestContext(t)
	cetcdClient := patchCetcdSnapshotPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshotPolicies", func(req *cetcdv20220325.DescribeEtcdSnapshotPoliciesRequest) (*cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cetcdSnapshotPolicyTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cetcdSnapshotPolicyTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestCetcdEtcdSnapshotPolicyUpdateSuccess verifies Update sends the planned
// backup settings to the modify request and keeps every KNOWN planned value
// verbatim.
func TestCetcdEtcdSnapshotPolicyUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdSnapshotPolicyTestContext(t)
	cetcdClient := patchCetcdSnapshotPolicySdkClient(patches, ctx.client)

	var captured *cetcdv20220325.ModifyEtcdSnapshotPolicyRequest
	patches.ApplyMethodFunc(cetcdClient, "ModifyEtcdSnapshotPolicy", func(req *cetcdv20220325.ModifyEtcdSnapshotPolicyRequest) (*cetcdv20220325.ModifyEtcdSnapshotPolicyResponse, error) {
		captured = req

		return &cetcdv20220325.ModifyEtcdSnapshotPolicyResponse{Response: &cetcdv20220325.ModifyEtcdSnapshotPolicyResponseParams{
			RequestId: cetcdSnapshotPolicyStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(cetcdClient, "DescribeEtcdSnapshotPolicies", func(req *cetcdv20220325.DescribeEtcdSnapshotPoliciesRequest) (*cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse, error) {
		// the cloud echoes an interval that differs from the plan: a KNOWN
		// planned value must still be written back verbatim
		normalized := cetcdSnapshotPolicyTestItem()
		normalized.BackupSettings.BackupInterval = cetcdSnapshotPolicyInt64(3600)

		return &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse{Response: &cetcdv20220325.DescribeEtcdSnapshotPoliciesResponseParams{
			SnapshotPolicies: []*cetcdv20220325.EtcdSnapshotPolicy{normalized},
			RequestId:        cetcdSnapshotPolicyStr("fake-request-id"),
		}}, nil
	})

	plannedModel := cetcdSnapshotPolicyTestModel()
	plannedModel.BackupSettings = cetcdSnapshotPolicyTestBackupSettings(
		types.Int64Value(43200),
		types.Int64Value(cetcdSnapshotPolicyTestMaxCount),
		types.StringValue(cetcdSnapshotPolicyTestUser),
		types.StringValue(cetcdSnapshotPolicyTestPassword),
		types.StringValue(cetcdSnapshotPolicyTestBucketName),
	)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cetcdSnapshotPolicyTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, cetcdSnapshotPolicyTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyEtcdSnapshotPolicy request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != cetcdSnapshotPolicyTestInstanceId {
		t.Errorf("update request instance_id = %v, want %q", captured.InstanceId, cetcdSnapshotPolicyTestInstanceId)
	}
	if captured.SnapshotPolicyName == nil || *captured.SnapshotPolicyName != cetcdSnapshotPolicyTestName {
		t.Errorf("update request snapshot_policy_name = %v, want %q", captured.SnapshotPolicyName, cetcdSnapshotPolicyTestName)
	}
	if captured.BackupSettings == nil || captured.BackupSettings.BackupInterval == nil || *captured.BackupSettings.BackupInterval != 43200 {
		t.Errorf("update request backup_interval = %v, want the planned 43200", captured.BackupSettings)
	}

	var got svcetcd.CetcdEtcdSnapshotPolicyResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cetcdSnapshotPolicyTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), cetcdSnapshotPolicyTestId)
	}
	settings := cetcdSnapshotPolicyTestBackupSettingsModel(t, got)
	if settings.BackupInterval.ValueInt64() != 43200 {
		t.Errorf("backup_interval = %d, want the planned 43200 (never the diverging cloud value)", settings.BackupInterval.ValueInt64())
	}
}

// TestCetcdEtcdSnapshotPolicyUpdateNoChange verifies that a plan whose
// backup_settings equal the state calls NO write API; the read-back still
// runs.
func TestCetcdEtcdSnapshotPolicyUpdateNoChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdSnapshotPolicyTestContext(t)
	cetcdClient := patchCetcdSnapshotPolicySdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(cetcdClient, "ModifyEtcdSnapshotPolicy", func(req *cetcdv20220325.ModifyEtcdSnapshotPolicyRequest) (*cetcdv20220325.ModifyEtcdSnapshotPolicyResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	stubCetcdSnapshotPolicyDescribe(patches, cetcdClient, []*cetcdv20220325.EtcdSnapshotPolicy{cetcdSnapshotPolicyTestItem()})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cetcdSnapshotPolicyTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, cetcdSnapshotPolicyTestModel()),
			State: ctx.state(t, cetcdSnapshotPolicyTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if modifyCalls != 0 {
		t.Errorf("ModifyEtcdSnapshotPolicy was called %d time(s) for a no-change plan", modifyCalls)
	}

	var got svcetcd.CetcdEtcdSnapshotPolicyResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cetcdSnapshotPolicyTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cetcdSnapshotPolicyTestId)
	}
}

// TestCetcdEtcdSnapshotPolicyDeleteSuccess verifies Delete sends the delete
// request with the tracked locator segments.
func TestCetcdEtcdSnapshotPolicyDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdSnapshotPolicyTestContext(t)
	cetcdClient := patchCetcdSnapshotPolicySdkClient(patches, ctx.client)

	var captured *cetcdv20220325.DeleteEtcdSnapshotPolicyRequest
	patches.ApplyMethodFunc(cetcdClient, "DeleteEtcdSnapshotPolicy", func(req *cetcdv20220325.DeleteEtcdSnapshotPolicyRequest) (*cetcdv20220325.DeleteEtcdSnapshotPolicyResponse, error) {
		captured = req

		return &cetcdv20220325.DeleteEtcdSnapshotPolicyResponse{Response: &cetcdv20220325.DeleteEtcdSnapshotPolicyResponseParams{
			RequestId: cetcdSnapshotPolicyStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cetcdSnapshotPolicyTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteEtcdSnapshotPolicy request is nil")
	}
	if captured.InstanceId == nil || *captured.InstanceId != cetcdSnapshotPolicyTestInstanceId {
		t.Errorf("delete request instance_id = %v, want %q", captured.InstanceId, cetcdSnapshotPolicyTestInstanceId)
	}
	if captured.SnapshotPolicyName == nil || *captured.SnapshotPolicyName != cetcdSnapshotPolicyTestName {
		t.Errorf("delete request snapshot_policy_name = %v, want %q", captured.SnapshotPolicyName, cetcdSnapshotPolicyTestName)
	}
}

// TestCetcdEtcdSnapshotPolicyDeleteApiError verifies a delete failure
// surfaces as an error diagnostic.
func TestCetcdEtcdSnapshotPolicyDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCetcdSnapshotPolicyTestContext(t)
	cetcdClient := patchCetcdSnapshotPolicySdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cetcdClient, "DeleteEtcdSnapshotPolicy", func(req *cetcdv20220325.DeleteEtcdSnapshotPolicyRequest) (*cetcdv20220325.DeleteEtcdSnapshotPolicyResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cetcdSnapshotPolicyTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestCetcdEtcdSnapshotPolicyImportState verifies the composite id is split
// into the two locator attributes.
func TestCetcdEtcdSnapshotPolicyImportState(t *testing.T) {
	ctx := newCetcdSnapshotPolicyTestContext(t)

	importable, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	var importResp resource.ImportStateResponse
	importResp.State.Schema = ctx.schema
	importResp.State.Raw = tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil)
	importable.ImportState(context.Background(), resource.ImportStateRequest{ID: cetcdSnapshotPolicyTestId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics.Errors())
	}

	var got svcetcd.CetcdEtcdSnapshotPolicyResourceModel
	if diags := importResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cetcdSnapshotPolicyTestId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), cetcdSnapshotPolicyTestId)
	}
	if got.InstanceId.ValueString() != cetcdSnapshotPolicyTestInstanceId {
		t.Errorf("instance_id = %q, want %q", got.InstanceId.ValueString(), cetcdSnapshotPolicyTestInstanceId)
	}
	if got.SnapshotPolicyName.ValueString() != cetcdSnapshotPolicyTestName {
		t.Errorf("snapshot_policy_name = %q, want %q", got.SnapshotPolicyName.ValueString(), cetcdSnapshotPolicyTestName)
	}
}
