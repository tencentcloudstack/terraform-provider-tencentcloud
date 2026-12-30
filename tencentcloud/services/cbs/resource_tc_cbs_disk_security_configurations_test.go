package cbs_test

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
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	cbsv20170312 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cbs/v20170312"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcbs "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cbs"
)

const (
	cbsDiskSecurityConfigurationsTestImportedId = "imported-id"
	cbsDiskSecurityConfigurationsTestAzA        = "ap-guangzhou-3"
	cbsDiskSecurityConfigurationsTestAzB        = "ap-shanghai-2"
	cbsDiskSecurityConfigurationsTestAzDrifted  = "ap-beijing-3"
)

func cbsDiskSecurityConfigurationsTestStr(v string) *string { return &v }

func cbsDiskSecurityConfigurationsTestSet(vals ...string) types.Set {
	elems := make([]attr.Value, 0, len(vals))
	for _, v := range vals {
		elems = append(elems, types.StringValue(v))
	}

	return types.SetValueMust(types.StringType, elems)
}

// cbsDiskSecurityConfigurationsTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an explicit typed null value.
func cbsDiskSecurityConfigurationsTestModel() svcbs.CbsDiskSecurityConfigurationsResourceModel {
	return svcbs.CbsDiskSecurityConfigurationsResourceModel{
		Id:                     types.StringValue(cbsDiskSecurityConfigurationsTestImportedId),
		BindAutoSnapshotPolicy: cbsDiskSecurityConfigurationsTestSet(cbsDiskSecurityConfigurationsTestAzA),
		BackupDeleteDisk:       cbsDiskSecurityConfigurationsTestSet(cbsDiskSecurityConfigurationsTestAzB),
	}
}

// cbsDiskSecurityConfigurationsTestCreatePlan is the plan of a real CREATE:
// the Computed `id` is UNKNOWN there (the provider mints it with
// fwHelper.BuildToken()); the configured sets keep their planned values.
func cbsDiskSecurityConfigurationsTestCreatePlan() svcbs.CbsDiskSecurityConfigurationsResourceModel {
	m := cbsDiskSecurityConfigurationsTestModel()
	m.Id = types.StringUnknown()

	return m
}

// newCbsDiskSecurityConfigurationsTestContext wires the resource to a
// configured client and loads its schema.
type cbsDiskSecurityConfigurationsTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCbsDiskSecurityConfigurationsTestContext(t *testing.T) *cbsDiskSecurityConfigurationsTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svcbs.NewCbsDiskSecurityConfigurationsResource()
	configured, ok := res.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithConfigure")
	}

	var configureResp resource.ConfigureResponse
	configured.Configure(
		context.Background(),
		resource.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: client}},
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

	return &cbsDiskSecurityConfigurationsTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *cbsDiskSecurityConfigurationsTestContext) plan(t *testing.T, m svcbs.CbsDiskSecurityConfigurationsResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cbsDiskSecurityConfigurationsTestContext) state(t *testing.T, m svcbs.CbsDiskSecurityConfigurationsResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchCbsDiskSecurityConfigurationsSdkClient stubs the versioned client
// accessor and returns the mock SDK client whose methods are patched next.
func patchCbsDiskSecurityConfigurationsSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cbsv20170312.Client {
	cbsClient := &cbsv20170312.Client{}
	patches.ApplyMethodReturn(client, "UseCbsV20170312Client", cbsClient)

	return cbsClient
}

// stubCbsDiskSecurityConfigurationsDescribe stubs DescribeDiskSecurityConfigurations
// with the given availability-zone lists (nil lists model a response without
// any configuration, which the service layer turns into fwHelper.ErrNotFound).
func stubCbsDiskSecurityConfigurationsDescribe(patches *gomonkey.Patches, cbsClient *cbsv20170312.Client, bindAuto, backupDelete []*string) {
	patches.ApplyMethodFunc(cbsClient, "DescribeDiskSecurityConfigurations", func(request *cbsv20170312.DescribeDiskSecurityConfigurationsRequest) (*cbsv20170312.DescribeDiskSecurityConfigurationsResponse, error) {
		return &cbsv20170312.DescribeDiskSecurityConfigurationsResponse{Response: &cbsv20170312.DescribeDiskSecurityConfigurationsResponseParams{
			BindAutoSnapshotPolicy: bindAuto,
			BackupDeleteDisk:       backupDelete,
			RequestId:              cbsDiskSecurityConfigurationsTestStr("fake-request-id"),
		}}, nil
	})
}

// stubCbsDiskSecurityConfigurationsModify stubs the write API and captures its
// request.
func stubCbsDiskSecurityConfigurationsModify(patches *gomonkey.Patches, cbsClient *cbsv20170312.Client, captured **cbsv20170312.ModifyDiskSecurityConfigurationsRequest) {
	patches.ApplyMethodFunc(cbsClient, "ModifyDiskSecurityConfigurations", func(request *cbsv20170312.ModifyDiskSecurityConfigurationsRequest) (*cbsv20170312.ModifyDiskSecurityConfigurationsResponse, error) {
		*captured = request

		return &cbsv20170312.ModifyDiskSecurityConfigurationsResponse{Response: &cbsv20170312.ModifyDiskSecurityConfigurationsResponseParams{
			RequestId: cbsDiskSecurityConfigurationsTestStr("fake-request-id"),
		}}, nil
	})
}

// TestCbsDiskSecurityConfigurationsMetadata verifies the registered type name.
func TestCbsDiskSecurityConfigurationsMetadata(t *testing.T) {
	r := svcbs.NewCbsDiskSecurityConfigurationsResource()

	var resp resource.MetadataResponse
	r.Metadata(context.Background(), resource.MetadataRequest{}, &resp)

	if resp.TypeName != "tencentcloud_cbs_disk_security_configurations" {
		t.Errorf("TypeName = %q, want tencentcloud_cbs_disk_security_configurations", resp.TypeName)
	}
}

// TestCbsDiskSecurityConfigurationsSchemaHasNoLocator verifies a form-B
// configuration exposes no locator attribute (its write API takes none).
func TestCbsDiskSecurityConfigurationsSchemaHasNoLocator(t *testing.T) {
	ctx := newCbsDiskSecurityConfigurationsTestContext(t)

	for _, name := range []string{"availability_zone", "zone", "account_id", "instance_id"} {
		if _, ok := ctx.schema.Attributes[name]; ok {
			t.Errorf("a form-B config must not declare a locator attribute, found %q", name)
		}
	}
	for _, name := range []string{"id", "bind_auto_snapshot_policy", "backup_delete_disk"} {
		if _, ok := ctx.schema.Attributes[name]; !ok {
			t.Errorf("attribute %q is missing from the schema", name)
		}
	}
}

// TestCbsDiskSecurityConfigurationsCreateSuccess verifies Create mints the
// state id with fwHelper.BuildToken(), sends the configured sets through
// ModifyDiskSecurityConfigurations and keeps the known planned values.
func TestCbsDiskSecurityConfigurationsCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationsTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationsSdkClient(patches, ctx.client)

	var captured *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationsModify(patches, cbsClient, &captured)
	stubCbsDiskSecurityConfigurationsDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzA)},
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzB)})

	model := cbsDiskSecurityConfigurationsTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyDiskSecurityConfigurations request is nil")
	}
	if len(captured.BindAutoSnapshotPolicy) != 1 || captured.BindAutoSnapshotPolicy[0] == nil || *captured.BindAutoSnapshotPolicy[0] != cbsDiskSecurityConfigurationsTestAzA {
		t.Errorf("request bind_auto_snapshot_policy = %v, want [%q]", captured.BindAutoSnapshotPolicy, cbsDiskSecurityConfigurationsTestAzA)
	}
	if len(captured.BackupDeleteDisk) != 1 || captured.BackupDeleteDisk[0] == nil || *captured.BackupDeleteDisk[0] != cbsDiskSecurityConfigurationsTestAzB {
		t.Errorf("request backup_delete_disk = %v, want [%q]", captured.BackupDeleteDisk, cbsDiskSecurityConfigurationsTestAzB)
	}

	var got svcbs.CbsDiskSecurityConfigurationsResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	// The id is an opaque provider-minted token (fwHelper.BuildToken encodes
	// 16 random bytes as base64 -> 24 characters): assert its shape, never its
	// value.
	minted := got.Id.ValueString()
	if len(minted) != 24 {
		t.Errorf("id = %q, want a 24-character provider-minted token", minted)
	}
	if minted == cbsDiskSecurityConfigurationsTestImportedId {
		t.Error("id must be minted by Create, not copied from the plan")
	}
	if !got.BindAutoSnapshotPolicy.Equal(model.BindAutoSnapshotPolicy) {
		t.Errorf("bind_auto_snapshot_policy = %v, want the planned value", got.BindAutoSnapshotPolicy)
	}
	if !got.BackupDeleteDisk.Equal(model.BackupDeleteDisk) {
		t.Errorf("backup_delete_disk = %v, want the planned value", got.BackupDeleteDisk)
	}
}

// TestCbsDiskSecurityConfigurationsCreateAdoptsCloudForUnknown verifies the
// apply read-back resolves unknown planned sets from the cloud response.
func TestCbsDiskSecurityConfigurationsCreateAdoptsCloudForUnknown(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationsTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationsSdkClient(patches, ctx.client)

	var captured *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationsModify(patches, cbsClient, &captured)
	stubCbsDiskSecurityConfigurationsDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzA)},
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzB)})

	model := cbsDiskSecurityConfigurationsTestModel()
	model.Id = types.StringUnknown()
	model.BindAutoSnapshotPolicy = types.SetUnknown(types.StringType)
	model.BackupDeleteDisk = types.SetUnknown(types.StringType)

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svcbs.CbsDiskSecurityConfigurationsResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	var bindZones []string
	if diags := got.BindAutoSnapshotPolicy.ElementsAs(context.Background(), &bindZones, false); diags.HasError() {
		t.Fatalf("bind_auto_snapshot_policy: %v", diags.Errors())
	}
	if len(bindZones) != 1 || bindZones[0] != cbsDiskSecurityConfigurationsTestAzA {
		t.Errorf("bind_auto_snapshot_policy = %v, want the cloud value [%q]", bindZones, cbsDiskSecurityConfigurationsTestAzA)
	}
	var backupZones []string
	if diags := got.BackupDeleteDisk.ElementsAs(context.Background(), &backupZones, false); diags.HasError() {
		t.Fatalf("backup_delete_disk: %v", diags.Errors())
	}
	if len(backupZones) != 1 || backupZones[0] != cbsDiskSecurityConfigurationsTestAzB {
		t.Errorf("backup_delete_disk = %v, want the cloud value [%q]", backupZones, cbsDiskSecurityConfigurationsTestAzB)
	}
}

// TestCbsDiskSecurityConfigurationsCreateApiError verifies a write failure
// surfaces as an error diagnostic.
func TestCbsDiskSecurityConfigurationsCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationsTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationsSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "ModifyDiskSecurityConfigurations", func(request *cbsv20170312.ModifyDiskSecurityConfigurationsRequest) (*cbsv20170312.ModifyDiskSecurityConfigurationsResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := cbsDiskSecurityConfigurationsTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCbsDiskSecurityConfigurationsReadSuccess verifies Read needs no
// id-derived request field and fills an imported (all-null) model from the
// cloud.
func TestCbsDiskSecurityConfigurationsReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationsTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationsSdkClient(patches, ctx.client)
	stubCbsDiskSecurityConfigurationsDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzA)},
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzB)})

	imported := cbsDiskSecurityConfigurationsTestModel()
	imported.BindAutoSnapshotPolicy = types.SetNull(types.StringType)
	imported.BackupDeleteDisk = types.SetNull(types.StringType)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcbs.CbsDiskSecurityConfigurationsResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cbsDiskSecurityConfigurationsTestImportedId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), cbsDiskSecurityConfigurationsTestImportedId)
	}
	var bindZones []string
	if diags := got.BindAutoSnapshotPolicy.ElementsAs(context.Background(), &bindZones, false); diags.HasError() {
		t.Fatalf("bind_auto_snapshot_policy: %v", diags.Errors())
	}
	if len(bindZones) != 1 || bindZones[0] != cbsDiskSecurityConfigurationsTestAzA {
		t.Errorf("bind_auto_snapshot_policy = %v, want the cloud value [%q]", bindZones, cbsDiskSecurityConfigurationsTestAzA)
	}
	var backupZones []string
	if diags := got.BackupDeleteDisk.ElementsAs(context.Background(), &backupZones, false); diags.HasError() {
		t.Fatalf("backup_delete_disk: %v", diags.Errors())
	}
	if len(backupZones) != 1 || backupZones[0] != cbsDiskSecurityConfigurationsTestAzB {
		t.Errorf("backup_delete_disk = %v, want the cloud value [%q]", backupZones, cbsDiskSecurityConfigurationsTestAzB)
	}
}

// TestCbsDiskSecurityConfigurationsReadRecordsDrift verifies Read records the
// cloud value when it differs from the state.
func TestCbsDiskSecurityConfigurationsReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationsTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationsSdkClient(patches, ctx.client)
	stubCbsDiskSecurityConfigurationsDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzDrifted)},
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzB)})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsDiskSecurityConfigurationsTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsDiskSecurityConfigurationsTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcbs.CbsDiskSecurityConfigurationsResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	var bindZones []string
	if diags := got.BindAutoSnapshotPolicy.ElementsAs(context.Background(), &bindZones, false); diags.HasError() {
		t.Fatalf("bind_auto_snapshot_policy: %v", diags.Errors())
	}
	if len(bindZones) != 1 || bindZones[0] != cbsDiskSecurityConfigurationsTestAzDrifted {
		t.Errorf("bind_auto_snapshot_policy = %v, want the drifted cloud value [%q]", bindZones, cbsDiskSecurityConfigurationsTestAzDrifted)
	}
}

// TestCbsDiskSecurityConfigurationsReadNotFound verifies that a describe
// answer without any configuration object (fwHelper.ErrNotFound) drops the
// resource from state.
func TestCbsDiskSecurityConfigurationsReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationsTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationsSdkClient(patches, ctx.client)
	stubCbsDiskSecurityConfigurationsDescribe(patches, cbsClient, nil, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsDiskSecurityConfigurationsTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsDiskSecurityConfigurationsTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCbsDiskSecurityConfigurationsReadApiError verifies a describe failure
// surfaces as an error diagnostic.
func TestCbsDiskSecurityConfigurationsReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationsTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationsSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "DescribeDiskSecurityConfigurations", func(request *cbsv20170312.DescribeDiskSecurityConfigurationsRequest) (*cbsv20170312.DescribeDiskSecurityConfigurationsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsDiskSecurityConfigurationsTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsDiskSecurityConfigurationsTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCbsDiskSecurityConfigurationsUpdateSuccess verifies Update shares the
// write path and keeps the existing state id — never mints a new one.
func TestCbsDiskSecurityConfigurationsUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationsTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationsSdkClient(patches, ctx.client)

	var captured *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationsModify(patches, cbsClient, &captured)
	stubCbsDiskSecurityConfigurationsDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzA)},
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzB)})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cbsDiskSecurityConfigurationsTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, cbsDiskSecurityConfigurationsTestModel()),
			State: ctx.state(t, cbsDiskSecurityConfigurationsTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyDiskSecurityConfigurations request is nil")
	}

	var got svcbs.CbsDiskSecurityConfigurationsResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cbsDiskSecurityConfigurationsTestImportedId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), cbsDiskSecurityConfigurationsTestImportedId)
	}
}

// TestCbsDiskSecurityConfigurationsUpdateKeepsPlannedValues verifies the apply
// path keeps every KNOWN planned value verbatim even when the read-back
// reports a different one.
func TestCbsDiskSecurityConfigurationsUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationsTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationsSdkClient(patches, ctx.client)

	var captured *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationsModify(patches, cbsClient, &captured)
	stubCbsDiskSecurityConfigurationsDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzDrifted)},
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzDrifted)})

	planned := cbsDiskSecurityConfigurationsTestModel()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cbsDiskSecurityConfigurationsTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, cbsDiskSecurityConfigurationsTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcbs.CbsDiskSecurityConfigurationsResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	var bindZones []string
	if diags := got.BindAutoSnapshotPolicy.ElementsAs(context.Background(), &bindZones, false); diags.HasError() {
		t.Fatalf("bind_auto_snapshot_policy: %v", diags.Errors())
	}
	if len(bindZones) != 1 || bindZones[0] != cbsDiskSecurityConfigurationsTestAzA {
		t.Errorf("bind_auto_snapshot_policy = %v, want the planned value [%q] (never the diverging cloud value)", bindZones, cbsDiskSecurityConfigurationsTestAzA)
	}
}

// TestCbsDiskSecurityConfigurationsUpdateKeepsOmittedNull verifies an omitted
// Optional+Computed set planned as null stays null even when the cloud
// reports a value, and is omitted from the write request.
func TestCbsDiskSecurityConfigurationsUpdateKeepsOmittedNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationsTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationsSdkClient(patches, ctx.client)

	var captured *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationsModify(patches, cbsClient, &captured)
	stubCbsDiskSecurityConfigurationsDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzA)},
		[]*string{cbsDiskSecurityConfigurationsTestStr(cbsDiskSecurityConfigurationsTestAzB)})

	planned := cbsDiskSecurityConfigurationsTestModel()
	planned.BackupDeleteDisk = types.SetNull(types.StringType)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cbsDiskSecurityConfigurationsTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, cbsDiskSecurityConfigurationsTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyDiskSecurityConfigurations request is nil")
	}
	if captured.BackupDeleteDisk != nil {
		t.Errorf("backup_delete_disk = %v, want it omitted from the request (planned null)", captured.BackupDeleteDisk)
	}

	var got svcbs.CbsDiskSecurityConfigurationsResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.BackupDeleteDisk.IsNull() {
		t.Errorf("backup_delete_disk = %v, want it to stay null (planned null, never the cloud value)", got.BackupDeleteDisk)
	}
}

// TestCbsDiskSecurityConfigurationsDeleteIsNoop verifies Delete calls no API:
// the account-level configuration is not reset by destroying the resource.
func TestCbsDiskSecurityConfigurationsDeleteIsNoop(t *testing.T) {
	ctx := newCbsDiskSecurityConfigurationsTestContext(t)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cbsDiskSecurityConfigurationsTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}
}

// importCbsDiskSecurityConfigurations drives ImportState with the given id and
// returns whether it failed plus the id written into state.
func importCbsDiskSecurityConfigurations(t *testing.T, ctx *cbsDiskSecurityConfigurationsTestContext, id string) (bool, string) {
	t.Helper()

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: id}, &resp)
	if resp.Diagnostics.HasError() {
		return true, ""
	}

	var got svcbs.CbsDiskSecurityConfigurationsResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCbsDiskSecurityConfigurationsImportAcceptsAnyNonEmptyId verifies the id
// of a form-B configuration carries no cloud meaning: any non-empty string is
// taken as-is.
func TestCbsDiskSecurityConfigurationsImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCbsDiskSecurityConfigurationsTestContext(t)

	for _, id := range []string{cbsDiskSecurityConfigurationsTestImportedId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := importCbsDiskSecurityConfigurations(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCbsDiskSecurityConfigurationsImportRejectsEmptyId verifies an empty or
// whitespace-only import id is rejected instead of landing in state.
func TestCbsDiskSecurityConfigurationsImportRejectsEmptyId(t *testing.T) {
	ctx := newCbsDiskSecurityConfigurationsTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCbsDiskSecurityConfigurations(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
