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
	cbsDiskSecurityConfigurationTestImportedId = "imported-id"
	cbsDiskSecurityConfigurationTestRegion     = "ap-guangzhou"
	cbsDiskSecurityConfigurationTestAzA        = "ap-guangzhou-3"
	cbsDiskSecurityConfigurationTestAzB        = "ap-shanghai-2"
	cbsDiskSecurityConfigurationTestAzDrifted  = "ap-beijing-3"
)

func cbsDiskSecurityConfigurationTestStr(v string) *string { return &v }

func cbsDiskSecurityConfigurationTestSet(vals ...string) types.Set {
	elems := make([]attr.Value, 0, len(vals))
	for _, v := range vals {
		elems = append(elems, types.StringValue(v))
	}

	return types.SetValueMust(types.StringType, elems)
}

// cbsDiskSecurityConfigurationTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an explicit typed null value.
func cbsDiskSecurityConfigurationTestModel() svcbs.CbsDiskSecurityConfigurationResourceModel {
	return svcbs.CbsDiskSecurityConfigurationResourceModel{
		Id:                     types.StringValue(cbsDiskSecurityConfigurationTestImportedId),
		BindAutoSnapshotPolicy: cbsDiskSecurityConfigurationTestSet(cbsDiskSecurityConfigurationTestAzA),
		BackupDeleteDisk:       cbsDiskSecurityConfigurationTestSet(cbsDiskSecurityConfigurationTestAzB),
	}
}

// cbsDiskSecurityConfigurationTestCreatePlan is the plan of a real CREATE:
// the Computed `id` is UNKNOWN there (Create sets it to the client region);
// the configured sets keep their planned values.
func cbsDiskSecurityConfigurationTestCreatePlan() svcbs.CbsDiskSecurityConfigurationResourceModel {
	m := cbsDiskSecurityConfigurationTestModel()
	m.Id = types.StringUnknown()

	return m
}

// newCbsDiskSecurityConfigurationTestContext wires the resource to a
// configured client and loads its schema.
type cbsDiskSecurityConfigurationTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newCbsDiskSecurityConfigurationTestContext(t *testing.T) *cbsDiskSecurityConfigurationTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{Region: cbsDiskSecurityConfigurationTestRegion}

	res := svcbs.NewCbsDiskSecurityConfigurationResource()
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

	return &cbsDiskSecurityConfigurationTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *cbsDiskSecurityConfigurationTestContext) plan(t *testing.T, m svcbs.CbsDiskSecurityConfigurationResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *cbsDiskSecurityConfigurationTestContext) state(t *testing.T, m svcbs.CbsDiskSecurityConfigurationResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchCbsDiskSecurityConfigurationSdkClient stubs the versioned client
// accessor and returns the mock SDK client whose methods are patched next.
func patchCbsDiskSecurityConfigurationSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *cbsv20170312.Client {
	cbsClient := &cbsv20170312.Client{}
	patches.ApplyMethodReturn(client, "UseCbsV20170312Client", cbsClient)

	return cbsClient
}

// stubCbsDiskSecurityConfigurationDescribe stubs DescribeDiskSecurityConfigurations
// with the given availability-zone lists (nil lists model a response without
// any configuration, which the service layer turns into fwHelper.ErrNotFound).
func stubCbsDiskSecurityConfigurationDescribe(patches *gomonkey.Patches, cbsClient *cbsv20170312.Client, bindAuto, backupDelete []*string) {
	patches.ApplyMethodFunc(cbsClient, "DescribeDiskSecurityConfigurations", func(request *cbsv20170312.DescribeDiskSecurityConfigurationsRequest) (*cbsv20170312.DescribeDiskSecurityConfigurationsResponse, error) {
		return &cbsv20170312.DescribeDiskSecurityConfigurationsResponse{Response: &cbsv20170312.DescribeDiskSecurityConfigurationsResponseParams{
			BindAutoSnapshotPolicy: bindAuto,
			BackupDeleteDisk:       backupDelete,
			RequestId:              cbsDiskSecurityConfigurationTestStr("fake-request-id"),
		}}, nil
	})
}

// stubCbsDiskSecurityConfigurationModify stubs the write API and captures its
// request.
func stubCbsDiskSecurityConfigurationModify(patches *gomonkey.Patches, cbsClient *cbsv20170312.Client, captured **cbsv20170312.ModifyDiskSecurityConfigurationsRequest) {
	patches.ApplyMethodFunc(cbsClient, "ModifyDiskSecurityConfigurations", func(request *cbsv20170312.ModifyDiskSecurityConfigurationsRequest) (*cbsv20170312.ModifyDiskSecurityConfigurationsResponse, error) {
		*captured = request

		return &cbsv20170312.ModifyDiskSecurityConfigurationsResponse{Response: &cbsv20170312.ModifyDiskSecurityConfigurationsResponseParams{
			RequestId: cbsDiskSecurityConfigurationTestStr("fake-request-id"),
		}}, nil
	})
}

// TestCbsDiskSecurityConfigurationMetadata verifies the registered type name.
func TestCbsDiskSecurityConfigurationMetadata(t *testing.T) {
	r := svcbs.NewCbsDiskSecurityConfigurationResource()

	var resp resource.MetadataResponse
	r.Metadata(context.Background(), resource.MetadataRequest{}, &resp)

	if resp.TypeName != "tencentcloud_cbs_disk_security_configuration" {
		t.Errorf("TypeName = %q, want tencentcloud_cbs_disk_security_configuration", resp.TypeName)
	}
}

// TestCbsDiskSecurityConfigurationSchemaHasNoLocator verifies a form-B
// configuration exposes no locator attribute (its write API takes none).
func TestCbsDiskSecurityConfigurationSchemaHasNoLocator(t *testing.T) {
	ctx := newCbsDiskSecurityConfigurationTestContext(t)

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

// TestCbsDiskSecurityConfigurationCreateSuccess verifies Create uses the
// client region as the state id, sends the configured sets through
// ModifyDiskSecurityConfigurations and keeps the known planned values.
func TestCbsDiskSecurityConfigurationCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)

	var captured *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationModify(patches, cbsClient, &captured)
	stubCbsDiskSecurityConfigurationDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzA)},
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzB)})

	model := cbsDiskSecurityConfigurationTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyDiskSecurityConfigurations request is nil")
	}
	if len(captured.BindAutoSnapshotPolicy) != 1 || captured.BindAutoSnapshotPolicy[0] == nil || *captured.BindAutoSnapshotPolicy[0] != cbsDiskSecurityConfigurationTestAzA {
		t.Errorf("request bind_auto_snapshot_policy = %v, want [%q]", captured.BindAutoSnapshotPolicy, cbsDiskSecurityConfigurationTestAzA)
	}
	if len(captured.BackupDeleteDisk) != 1 || captured.BackupDeleteDisk[0] == nil || *captured.BackupDeleteDisk[0] != cbsDiskSecurityConfigurationTestAzB {
		t.Errorf("request backup_delete_disk = %v, want [%q]", captured.BackupDeleteDisk, cbsDiskSecurityConfigurationTestAzB)
	}

	var got svcbs.CbsDiskSecurityConfigurationResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cbsDiskSecurityConfigurationTestRegion {
		t.Errorf("id = %q, want the client region %q", got.Id.ValueString(), cbsDiskSecurityConfigurationTestRegion)
	}
	if !got.BindAutoSnapshotPolicy.Equal(model.BindAutoSnapshotPolicy) {
		t.Errorf("bind_auto_snapshot_policy = %v, want the planned value", got.BindAutoSnapshotPolicy)
	}
	if !got.BackupDeleteDisk.Equal(model.BackupDeleteDisk) {
		t.Errorf("backup_delete_disk = %v, want the planned value", got.BackupDeleteDisk)
	}
}

// TestCbsDiskSecurityConfigurationCreateAdoptsCloudForUnknown verifies the
// apply read-back resolves unknown planned sets from the cloud response.
func TestCbsDiskSecurityConfigurationCreateAdoptsCloudForUnknown(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)

	var captured *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationModify(patches, cbsClient, &captured)
	stubCbsDiskSecurityConfigurationDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzA)},
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzB)})

	model := cbsDiskSecurityConfigurationTestModel()
	model.Id = types.StringUnknown()
	model.BindAutoSnapshotPolicy = types.SetUnknown(types.StringType)
	model.BackupDeleteDisk = types.SetUnknown(types.StringType)

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svcbs.CbsDiskSecurityConfigurationResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	var bindZones []string
	if diags := got.BindAutoSnapshotPolicy.ElementsAs(context.Background(), &bindZones, false); diags.HasError() {
		t.Fatalf("bind_auto_snapshot_policy: %v", diags.Errors())
	}
	if len(bindZones) != 1 || bindZones[0] != cbsDiskSecurityConfigurationTestAzA {
		t.Errorf("bind_auto_snapshot_policy = %v, want the cloud value [%q]", bindZones, cbsDiskSecurityConfigurationTestAzA)
	}
	var backupZones []string
	if diags := got.BackupDeleteDisk.ElementsAs(context.Background(), &backupZones, false); diags.HasError() {
		t.Fatalf("backup_delete_disk: %v", diags.Errors())
	}
	if len(backupZones) != 1 || backupZones[0] != cbsDiskSecurityConfigurationTestAzB {
		t.Errorf("backup_delete_disk = %v, want the cloud value [%q]", backupZones, cbsDiskSecurityConfigurationTestAzB)
	}
}

// TestCbsDiskSecurityConfigurationCreateApiError verifies a write failure
// surfaces as an error diagnostic.
func TestCbsDiskSecurityConfigurationCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "ModifyDiskSecurityConfigurations", func(request *cbsv20170312.ModifyDiskSecurityConfigurationsRequest) (*cbsv20170312.ModifyDiskSecurityConfigurationsResponse, error) {
		return nil, fmt.Errorf("update failed")
	})

	model := cbsDiskSecurityConfigurationTestCreatePlan()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestCbsDiskSecurityConfigurationReadSuccess verifies Read needs no
// id-derived request field and fills an imported (all-null) model from the
// cloud.
func TestCbsDiskSecurityConfigurationReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)
	stubCbsDiskSecurityConfigurationDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzA)},
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzB)})

	imported := cbsDiskSecurityConfigurationTestModel()
	imported.BindAutoSnapshotPolicy = types.SetNull(types.StringType)
	imported.BackupDeleteDisk = types.SetNull(types.StringType)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, imported)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, imported)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcbs.CbsDiskSecurityConfigurationResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cbsDiskSecurityConfigurationTestImportedId {
		t.Errorf("id = %q, want the untouched %q", got.Id.ValueString(), cbsDiskSecurityConfigurationTestImportedId)
	}
	var bindZones []string
	if diags := got.BindAutoSnapshotPolicy.ElementsAs(context.Background(), &bindZones, false); diags.HasError() {
		t.Fatalf("bind_auto_snapshot_policy: %v", diags.Errors())
	}
	if len(bindZones) != 1 || bindZones[0] != cbsDiskSecurityConfigurationTestAzA {
		t.Errorf("bind_auto_snapshot_policy = %v, want the cloud value [%q]", bindZones, cbsDiskSecurityConfigurationTestAzA)
	}
	var backupZones []string
	if diags := got.BackupDeleteDisk.ElementsAs(context.Background(), &backupZones, false); diags.HasError() {
		t.Fatalf("backup_delete_disk: %v", diags.Errors())
	}
	if len(backupZones) != 1 || backupZones[0] != cbsDiskSecurityConfigurationTestAzB {
		t.Errorf("backup_delete_disk = %v, want the cloud value [%q]", backupZones, cbsDiskSecurityConfigurationTestAzB)
	}
}

// TestCbsDiskSecurityConfigurationReadRecordsDrift verifies Read records the
// cloud value when it differs from the state.
func TestCbsDiskSecurityConfigurationReadRecordsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)
	stubCbsDiskSecurityConfigurationDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzDrifted)},
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzB)})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsDiskSecurityConfigurationTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsDiskSecurityConfigurationTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svcbs.CbsDiskSecurityConfigurationResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	var bindZones []string
	if diags := got.BindAutoSnapshotPolicy.ElementsAs(context.Background(), &bindZones, false); diags.HasError() {
		t.Fatalf("bind_auto_snapshot_policy: %v", diags.Errors())
	}
	if len(bindZones) != 1 || bindZones[0] != cbsDiskSecurityConfigurationTestAzDrifted {
		t.Errorf("bind_auto_snapshot_policy = %v, want the drifted cloud value [%q]", bindZones, cbsDiskSecurityConfigurationTestAzDrifted)
	}
}

// TestCbsDiskSecurityConfigurationReadNotFound verifies that a describe
// answer without any configuration object (fwHelper.ErrNotFound) drops the
// resource from state.
func TestCbsDiskSecurityConfigurationReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)
	stubCbsDiskSecurityConfigurationDescribe(patches, cbsClient, nil, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsDiskSecurityConfigurationTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsDiskSecurityConfigurationTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the configuration is confirmed gone")
	}
}

// TestCbsDiskSecurityConfigurationReadApiError verifies a describe failure
// surfaces as an error diagnostic.
func TestCbsDiskSecurityConfigurationReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "DescribeDiskSecurityConfigurations", func(request *cbsv20170312.DescribeDiskSecurityConfigurationsRequest) (*cbsv20170312.DescribeDiskSecurityConfigurationsResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, cbsDiskSecurityConfigurationTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, cbsDiskSecurityConfigurationTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestCbsDiskSecurityConfigurationUpdateSuccess verifies Update shares the
// write path and keeps the existing state id — never mints a new one.
func TestCbsDiskSecurityConfigurationUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)

	var captured *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationModify(patches, cbsClient, &captured)
	stubCbsDiskSecurityConfigurationDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzA)},
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzB)})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cbsDiskSecurityConfigurationTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, cbsDiskSecurityConfigurationTestModel()),
			State: ctx.state(t, cbsDiskSecurityConfigurationTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyDiskSecurityConfigurations request is nil")
	}

	var got svcbs.CbsDiskSecurityConfigurationResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != cbsDiskSecurityConfigurationTestImportedId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), cbsDiskSecurityConfigurationTestImportedId)
	}
}

// TestCbsDiskSecurityConfigurationUpdateKeepsPlannedValues verifies the apply
// path keeps every KNOWN planned value verbatim even when the read-back
// reports a different one.
func TestCbsDiskSecurityConfigurationUpdateKeepsPlannedValues(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)

	var captured *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationModify(patches, cbsClient, &captured)
	stubCbsDiskSecurityConfigurationDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzDrifted)},
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzDrifted)})

	planned := cbsDiskSecurityConfigurationTestModel()
	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cbsDiskSecurityConfigurationTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, planned),
			State: ctx.state(t, cbsDiskSecurityConfigurationTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	var got svcbs.CbsDiskSecurityConfigurationResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	var bindZones []string
	if diags := got.BindAutoSnapshotPolicy.ElementsAs(context.Background(), &bindZones, false); diags.HasError() {
		t.Fatalf("bind_auto_snapshot_policy: %v", diags.Errors())
	}
	if len(bindZones) != 1 || bindZones[0] != cbsDiskSecurityConfigurationTestAzA {
		t.Errorf("bind_auto_snapshot_policy = %v, want the planned value [%q] (never the diverging cloud value)", bindZones, cbsDiskSecurityConfigurationTestAzA)
	}
}

// TestCbsDiskSecurityConfigurationUpdateKeepsOmittedNull verifies an omitted
// Optional+Computed set planned as null stays null even when the cloud
// reports a value, and is omitted from the write request.
func TestCbsDiskSecurityConfigurationUpdateKeepsOmittedNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)

	var captured *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationModify(patches, cbsClient, &captured)
	stubCbsDiskSecurityConfigurationDescribe(patches, cbsClient,
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzA)},
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzB)})

	planned := cbsDiskSecurityConfigurationTestModel()
	planned.BackupDeleteDisk = types.SetNull(types.StringType)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cbsDiskSecurityConfigurationTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, cbsDiskSecurityConfigurationTestModel()),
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

	var got svcbs.CbsDiskSecurityConfigurationResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.BackupDeleteDisk.IsNull() {
		t.Errorf("backup_delete_disk = %v, want it to stay null (planned null, never the cloud value)", got.BackupDeleteDisk)
	}
}

// TestCbsDiskSecurityConfigurationUpdateEmptyFieldCallsDelete verifies an
// Update whose planned set is empty calls DeleteDiskSecurityConfigurations with
// that field set to true and keeps the emptied field out of the modify request.
func TestCbsDiskSecurityConfigurationUpdateEmptyFieldCallsDelete(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)

	var capturedModify *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationModify(patches, cbsClient, &capturedModify)

	var capturedDelete *cbsv20170312.DeleteDiskSecurityConfigurationsRequest
	patches.ApplyMethodFunc(cbsClient, "DeleteDiskSecurityConfigurations", func(request *cbsv20170312.DeleteDiskSecurityConfigurationsRequest) (*cbsv20170312.DeleteDiskSecurityConfigurationsResponse, error) {
		capturedDelete = request

		return &cbsv20170312.DeleteDiskSecurityConfigurationsResponse{Response: &cbsv20170312.DeleteDiskSecurityConfigurationsResponseParams{
			RequestId: cbsDiskSecurityConfigurationTestStr("fake-request-id"),
		}}, nil
	})
	stubCbsDiskSecurityConfigurationDescribe(patches, cbsClient,
		nil,
		[]*string{cbsDiskSecurityConfigurationTestStr(cbsDiskSecurityConfigurationTestAzB)})

	planned := cbsDiskSecurityConfigurationTestModel()
	planned.BindAutoSnapshotPolicy = cbsDiskSecurityConfigurationTestSet()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cbsDiskSecurityConfigurationTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, cbsDiskSecurityConfigurationTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if capturedDelete == nil {
		t.Fatal("DeleteDiskSecurityConfigurations request is nil")
	}
	if capturedDelete.BindAutoSnapshotPolicy == nil || !*capturedDelete.BindAutoSnapshotPolicy {
		t.Errorf("delete request bind_auto_snapshot_policy = %v, want true", capturedDelete.BindAutoSnapshotPolicy)
	}
	if capturedDelete.BackupDeleteDisk != nil {
		t.Errorf("delete request backup_delete_disk = %v, want nil", capturedDelete.BackupDeleteDisk)
	}
	if capturedModify == nil {
		t.Fatal("ModifyDiskSecurityConfigurations request is nil")
	}
	if capturedModify.BindAutoSnapshotPolicy != nil {
		t.Errorf("modify request bind_auto_snapshot_policy = %v, want nil (emptied field)", capturedModify.BindAutoSnapshotPolicy)
	}
	if len(capturedModify.BackupDeleteDisk) != 1 || capturedModify.BackupDeleteDisk[0] == nil || *capturedModify.BackupDeleteDisk[0] != cbsDiskSecurityConfigurationTestAzB {
		t.Errorf("modify request backup_delete_disk = %v, want [%q]", capturedModify.BackupDeleteDisk, cbsDiskSecurityConfigurationTestAzB)
	}
}

// TestCbsDiskSecurityConfigurationUpdateBothEmptyCallsDelete verifies an
// Update whose two planned sets are empty calls
// DeleteDiskSecurityConfigurations with both fields true and skips the modify
// request.
func TestCbsDiskSecurityConfigurationUpdateBothEmptyCallsDelete(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)

	var capturedModify *cbsv20170312.ModifyDiskSecurityConfigurationsRequest
	stubCbsDiskSecurityConfigurationModify(patches, cbsClient, &capturedModify)

	var capturedDelete *cbsv20170312.DeleteDiskSecurityConfigurationsRequest
	patches.ApplyMethodFunc(cbsClient, "DeleteDiskSecurityConfigurations", func(request *cbsv20170312.DeleteDiskSecurityConfigurationsRequest) (*cbsv20170312.DeleteDiskSecurityConfigurationsResponse, error) {
		capturedDelete = request

		return &cbsv20170312.DeleteDiskSecurityConfigurationsResponse{Response: &cbsv20170312.DeleteDiskSecurityConfigurationsResponseParams{
			RequestId: cbsDiskSecurityConfigurationTestStr("fake-request-id"),
		}}, nil
	})
	stubCbsDiskSecurityConfigurationDescribe(patches, cbsClient, []*string{}, []*string{})

	planned := cbsDiskSecurityConfigurationTestModel()
	planned.BindAutoSnapshotPolicy = cbsDiskSecurityConfigurationTestSet()
	planned.BackupDeleteDisk = cbsDiskSecurityConfigurationTestSet()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, cbsDiskSecurityConfigurationTestModel())
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:  ctx.plan(t, planned),
		State: ctx.state(t, cbsDiskSecurityConfigurationTestModel()),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if capturedModify != nil {
		t.Error("ModifyDiskSecurityConfigurations must not be called when both sets are emptied")
	}
	if capturedDelete == nil {
		t.Fatal("DeleteDiskSecurityConfigurations request is nil")
	}
	if capturedDelete.BindAutoSnapshotPolicy == nil || !*capturedDelete.BindAutoSnapshotPolicy {
		t.Errorf("delete request bind_auto_snapshot_policy = %v, want true", capturedDelete.BindAutoSnapshotPolicy)
	}
	if capturedDelete.BackupDeleteDisk == nil || !*capturedDelete.BackupDeleteDisk {
		t.Errorf("delete request backup_delete_disk = %v, want true", capturedDelete.BackupDeleteDisk)
	}
}

// TestCbsDiskSecurityConfigurationDeleteCallsApi verifies Delete calls
// DeleteDiskSecurityConfigurations and deletes both configuration items.
func TestCbsDiskSecurityConfigurationDeleteCallsApi(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)

	var captured *cbsv20170312.DeleteDiskSecurityConfigurationsRequest
	patches.ApplyMethodFunc(cbsClient, "DeleteDiskSecurityConfigurations", func(request *cbsv20170312.DeleteDiskSecurityConfigurationsRequest) (*cbsv20170312.DeleteDiskSecurityConfigurationsResponse, error) {
		captured = request

		return &cbsv20170312.DeleteDiskSecurityConfigurationsResponse{Response: &cbsv20170312.DeleteDiskSecurityConfigurationsResponseParams{
			RequestId: cbsDiskSecurityConfigurationTestStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cbsDiskSecurityConfigurationTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteDiskSecurityConfigurations request is nil")
	}
	if captured.BindAutoSnapshotPolicy == nil || !*captured.BindAutoSnapshotPolicy {
		t.Errorf("request bind_auto_snapshot_policy = %v, want true", captured.BindAutoSnapshotPolicy)
	}
	if captured.BackupDeleteDisk == nil || !*captured.BackupDeleteDisk {
		t.Errorf("request backup_delete_disk = %v, want true", captured.BackupDeleteDisk)
	}
}

// TestCbsDiskSecurityConfigurationDeleteApiError verifies a delete failure
// surfaces as an error diagnostic.
func TestCbsDiskSecurityConfigurationDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newCbsDiskSecurityConfigurationTestContext(t)
	cbsClient := patchCbsDiskSecurityConfigurationSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(cbsClient, "DeleteDiskSecurityConfigurations", func(request *cbsv20170312.DeleteDiskSecurityConfigurationsRequest) (*cbsv20170312.DeleteDiskSecurityConfigurationsResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, cbsDiskSecurityConfigurationTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// importCbsDiskSecurityConfiguration drives ImportState with the given id and
// returns whether it failed plus the id written into state.
func importCbsDiskSecurityConfiguration(t *testing.T, ctx *cbsDiskSecurityConfigurationTestContext, id string) (bool, string) {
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

	var got svcbs.CbsDiskSecurityConfigurationResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	return false, got.Id.ValueString()
}

// TestCbsDiskSecurityConfigurationImportAcceptsAnyNonEmptyId verifies the id
// of a form-B configuration carries no cloud meaning: any non-empty string is
// taken as-is.
func TestCbsDiskSecurityConfigurationImportAcceptsAnyNonEmptyId(t *testing.T) {
	ctx := newCbsDiskSecurityConfigurationTestContext(t)

	for _, id := range []string{cbsDiskSecurityConfigurationTestImportedId, "default", "any-id-12345", "  spaced id  "} {
		failed, got := importCbsDiskSecurityConfiguration(t, ctx, id)
		if failed || got != id {
			t.Errorf("import id %q: failed = %v, state id = %q, want it accepted unchanged", id, failed, got)
		}
	}
}

// TestCbsDiskSecurityConfigurationImportRejectsEmptyId verifies an empty or
// whitespace-only import id is rejected instead of landing in state.
func TestCbsDiskSecurityConfigurationImportRejectsEmptyId(t *testing.T) {
	ctx := newCbsDiskSecurityConfigurationTestContext(t)

	for _, id := range []string{"", "   ", "\t\n"} {
		failed, _ := importCbsDiskSecurityConfiguration(t, ctx, id)
		if !failed {
			t.Errorf("import id %q must be rejected: an empty id must never reach state", id)
		}
	}
}
