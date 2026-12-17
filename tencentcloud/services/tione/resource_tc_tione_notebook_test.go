package tione_test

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

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

const (
	tioneNotebookTestId         = "notebook-12345"
	tioneNotebookTestName       = "tf-example-notebook"
	tioneNotebookTestRenamed    = "tf-example-notebook-renamed"
	tioneNotebookTestNormalized = "tf-example-notebook-normalized"
	tioneNotebookTestChargeType = "POSTPAID_BY_HOUR"
	tioneNotebookTestInstType   = "TI.S.2XLARGE16.POST"
	tioneNotebookTestCpu        = uint64(8000)
	tioneNotebookTestMemory     = uint64(16384)
	tioneNotebookTestRepo       = "tf-example-repo"
	tioneNotebookTestTagKey     = "createdBy"
	tioneNotebookTestTagValue   = "terraform"
	tioneNotebookTestDriftTag   = "tag-drifted"
	tioneNotebookTestEnvName    = "TF_LOG"
	tioneNotebookTestEnvValue   = "DEBUG"
)

func tioneNotebookStr(v string) *string { return &v }

func tioneNotebookUint64(v uint64) *uint64 { return &v }

// tioneNotebookTestResourceConfAttrTypes mirrors the attribute types of the
// resource_conf object declared by the resource schema.
func tioneNotebookTestResourceConfAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"cpu":           types.Int64Type,
		"memory":        types.Int64Type,
		"gpu":           types.Int64Type,
		"gpu_type":      types.StringType,
		"instance_type": types.StringType,
	}
}

// tioneNotebookTestCFSConfigAttrTypes mirrors the attribute types of the CFS
// storage configuration object.
func tioneNotebookTestCFSConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":                types.StringType,
		"path":              types.StringType,
		"mount_type":        types.StringType,
		"protocol":          types.StringType,
		"is_preset_storage": types.BoolType,
	}
}

// tioneNotebookTestLogConfigAttrTypes mirrors the attribute types of the
// log_config object.
func tioneNotebookTestLogConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"logset_id": types.StringType,
		"topic_id":  types.StringType,
	}
}

// tioneNotebookTestTagAttrTypes mirrors the attribute types of a tags
// element.
func tioneNotebookTestTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

// tioneNotebookTestDataSetSourceAttrTypes mirrors the attribute types of the
// data_set_source object.
func tioneNotebookTestDataSetSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id": types.StringType,
	}
}

// tioneNotebookTestCOSSourceAttrTypes mirrors the attribute types of the
// cos_source object.
func tioneNotebookTestCOSSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"bucket":       types.StringType,
		"region":       types.StringType,
		"paths":        types.ListType{ElemType: types.StringType},
		"mount_params": types.StringType,
	}
}

// tioneNotebookTestHDFSSourceAttrTypes mirrors the attribute types of the
// hdfs_source object.
func tioneNotebookTestHDFSSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":   types.StringType,
		"path": types.StringType,
	}
}

// tioneNotebookTestGooseFSAttrTypes mirrors the attribute types of the
// GooseFS storage configuration object.
func tioneNotebookTestGooseFSAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":            types.StringType,
		"type":          types.StringType,
		"path":          types.StringType,
		"name_space":    types.StringType,
		"mount_options": types.StringType,
		"fuse_options":  types.StringType,
	}
}

// tioneNotebookTestCFSTurboSourceAttrTypes mirrors the attribute types of
// the cfs_turbo_source object.
func tioneNotebookTestCFSTurboSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":   types.StringType,
		"path": types.StringType,
	}
}

// tioneNotebookTestLocalDiskSourceAttrTypes mirrors the attribute types of
// the local_disk_source object.
func tioneNotebookTestLocalDiskSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"instance_id": types.StringType,
		"local_path":  types.StringType,
	}
}

// tioneNotebookTestCBSSourceAttrTypes mirrors the attribute types of the
// cbs_source object.
func tioneNotebookTestCBSSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"volume_size_in_gb": types.Int64Type,
	}
}

// tioneNotebookTestHostPathSourceAttrTypes mirrors the attribute types of
// the host_path_source object.
func tioneNotebookTestHostPathSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"path": types.StringType,
	}
}

// tioneNotebookTestPublicDataSourceAttrTypes mirrors the attribute types of
// the public_data_source object.
func tioneNotebookTestPublicDataSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"data_source_id": types.StringType,
		"sub_path":       types.StringType,
	}
}

// tioneNotebookTestDataConfigAttrTypes mirrors the attribute types of a
// data_configs element.
func tioneNotebookTestDataConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"mapping_path":       types.StringType,
		"data_source_usage":  types.StringType,
		"data_source_type":   types.StringType,
		"data_set_source":    types.ObjectType{AttrTypes: tioneNotebookTestDataSetSourceAttrTypes()},
		"cos_source":         types.ObjectType{AttrTypes: tioneNotebookTestCOSSourceAttrTypes()},
		"cfs_source":         types.ObjectType{AttrTypes: tioneNotebookTestCFSConfigAttrTypes()},
		"hdfs_source":        types.ObjectType{AttrTypes: tioneNotebookTestHDFSSourceAttrTypes()},
		"goosefs_source":     types.ObjectType{AttrTypes: tioneNotebookTestGooseFSAttrTypes()},
		"cfs_turbo_source":   types.ObjectType{AttrTypes: tioneNotebookTestCFSTurboSourceAttrTypes()},
		"local_disk_source":  types.ObjectType{AttrTypes: tioneNotebookTestLocalDiskSourceAttrTypes()},
		"cbs_source":         types.ObjectType{AttrTypes: tioneNotebookTestCBSSourceAttrTypes()},
		"host_path_source":   types.ObjectType{AttrTypes: tioneNotebookTestHostPathSourceAttrTypes()},
		"public_data_source": types.ObjectType{AttrTypes: tioneNotebookTestPublicDataSourceAttrTypes()},
		"read_only":          types.BoolType,
	}
}

// tioneNotebookTestImageSecretAttrTypes mirrors the attribute types of the
// image_secret object.
func tioneNotebookTestImageSecretAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key_id":    types.StringType,
		"username":  types.StringType,
		"password":  types.StringType,
		"secret_id": types.StringType,
	}
}

// tioneNotebookTestImageInfoAttrTypes mirrors the attribute types of the
// image_info object.
func tioneNotebookTestImageInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"image_type":             types.StringType,
		"image_url":              types.StringType,
		"registry_region":        types.StringType,
		"registry_id":            types.StringType,
		"allow_save_all_content": types.BoolType,
		"image_name":             types.StringType,
		"support_data_pipeline":  types.BoolType,
		"image_secret":           types.ObjectType{AttrTypes: tioneNotebookTestImageSecretAttrTypes()},
	}
}

// tioneNotebookTestSSHConfigAttrTypes mirrors the attribute types of the
// ssh_config object.
func tioneNotebookTestSSHConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":     types.BoolType,
		"public_key": types.StringType,
		"port":       types.Int64Type,
	}
}

// tioneNotebookTestResourceSupplyAttributeAttrTypes mirrors the attribute
// types of the resource_supply_attribute object.
func tioneNotebookTestResourceSupplyAttributeAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"supply_type":  types.StringType,
		"cluster_type": types.StringType,
	}
}

// tioneNotebookTestEnvVarAttrTypes mirrors the attribute types of an envs
// element.
func tioneNotebookTestEnvVarAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":       types.StringType,
		"value":      types.StringType,
		"is_private": types.BoolType,
	}
}

// tioneNotebookTestDetail builds the DescribeNotebook response item.
func tioneNotebookTestDetail() *tionev20211111.NotebookDetail {
	return &tionev20211111.NotebookDetail{
		Id:     tioneNotebookStr(tioneNotebookTestId),
		Name:   tioneNotebookStr(tioneNotebookTestName),
		Tags:   tioneNotebookTestTags(),
		Status: tioneNotebookStr("Running"),
		ResourceConf: &tionev20211111.ResourceConf{
			InstanceType: tioneNotebookStr(tioneNotebookTestInstType),
			Cpu:          tioneNotebookUint64(tioneNotebookTestCpu),
			Memory:       tioneNotebookUint64(tioneNotebookTestMemory),
		},
	}
}

// tioneNotebookTestTags builds the cloud-side tag list.
func tioneNotebookTestTags() []*tionev20211111.Tag {
	return []*tionev20211111.Tag{
		{TagKey: tioneNotebookStr(tioneNotebookTestTagKey), TagValue: tioneNotebookStr(tioneNotebookTestTagValue)},
	}
}

// tioneNotebookTestTagsSet builds the framework set form of the tags above.
func tioneNotebookTestTagsSet() types.Set {
	return types.SetValueMust(types.ObjectType{AttrTypes: tioneNotebookTestTagAttrTypes()}, []attr.Value{
		types.ObjectValueMust(tioneNotebookTestTagAttrTypes(), map[string]attr.Value{
			"tag_key":   types.StringValue(tioneNotebookTestTagKey),
			"tag_value": types.StringValue(tioneNotebookTestTagValue),
		}),
	})
}

// tioneNotebookTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an EXPLICIT TYPED null value — the raw zero
// value breaks tfsdk Plan/State reflection with "Value Conversion Error".
func tioneNotebookTestModel() svtione.TioneNotebookResourceModel {
	return svtione.TioneNotebookResourceModel{
		Id:         types.StringValue(tioneNotebookTestId),
		Name:       types.StringValue(tioneNotebookTestName),
		ChargeType: types.StringValue(tioneNotebookTestChargeType),
		ResourceConf: types.ObjectValueMust(tioneNotebookTestResourceConfAttrTypes(), map[string]attr.Value{
			"cpu":           types.Int64Null(),
			"memory":        types.Int64Null(),
			"gpu":           types.Int64Null(),
			"gpu_type":      types.StringNull(),
			"instance_type": types.StringValue(tioneNotebookTestInstType),
		}),
		LogEnable:            types.BoolValue(true),
		RootAccess:           types.BoolValue(true),
		AutoStopping:         types.BoolValue(true),
		DirectInternetAccess: types.BoolValue(false),
		TiProjectId:          types.StringNull(),
		ResourceGroupId:      types.StringNull(),
		VpcId:                types.StringNull(),
		SubnetId:             types.StringNull(),
		VolumeSourceType:     types.StringNull(),
		VolumeSizeInGB:       types.Int64Null(),
		VolumeSourceCFS:      types.ObjectNull(tioneNotebookTestCFSConfigAttrTypes()),
		LogConfig:            types.ObjectNull(tioneNotebookTestLogConfigAttrTypes()),
		LifecycleScriptId:    types.StringNull(),
		DefaultCodeRepoId:    types.StringNull(),
		AdditionalCodeRepoIds: types.SetValueMust(types.StringType, []attr.Value{
			types.StringValue(tioneNotebookTestRepo),
		}),
		AutomaticStopTime:   types.Int64Null(),
		Tags:                tioneNotebookTestTagsSet(),
		DataConfigs:         types.SetNull(types.ObjectType{AttrTypes: tioneNotebookTestDataConfigAttrTypes()}),
		ImageInfo:           types.ObjectNull(tioneNotebookTestImageInfoAttrTypes()),
		ImageType:           types.StringNull(),
		SSHConfig:           types.ObjectNull(tioneNotebookTestSSHConfigAttrTypes()),
		VolumeSourceGooseFS: types.ObjectNull(tioneNotebookTestGooseFSAttrTypes()),
		Description:         types.StringNull(),
		ResourceSupplyAttr:  types.ObjectNull(tioneNotebookTestResourceSupplyAttributeAttrTypes()),
		Queues:              types.SetNull(types.StringType),
		Envs:                types.SetNull(types.ObjectType{AttrTypes: tioneNotebookTestEnvVarAttrTypes()}),
	}
}

// assertTioneNotebookModel asserts the identity and the configured core
// attributes of the model.
func assertTioneNotebookModel(t *testing.T, m svtione.TioneNotebookResourceModel) {
	t.Helper()

	if m.Id.ValueString() != tioneNotebookTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), tioneNotebookTestId)
	}
	if m.Name.ValueString() != tioneNotebookTestName {
		t.Errorf("name = %q, want %q", m.Name.ValueString(), tioneNotebookTestName)
	}
	if m.ChargeType.ValueString() != tioneNotebookTestChargeType {
		t.Errorf("charge_type = %q, want %q", m.ChargeType.ValueString(), tioneNotebookTestChargeType)
	}
	if m.Tags.IsNull() || len(m.Tags.Elements()) != 1 {
		t.Fatalf("tags = %v, want one element", m.Tags)
	}
}

// patchTioneNotebookSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next (the
// two-level mode: the service methods are never patched).
func patchTioneNotebookSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// stubTioneNotebookDescribe stubs the describe API with the given detail.
func stubTioneNotebookDescribe(patches *gomonkey.Patches, tioneClient *tionev20211111.Client, detail *tionev20211111.NotebookDetail) {
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
			NotebookDetail: detail,
			RequestId:      tioneNotebookStr("fake-request-id"),
		}}, nil
	})
}

// tioneNotebookTestContext wires the resource to a configured client; the
// SDK client methods are stubbed per test case.
type tioneNotebookTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newTioneNotebookTestContext(t *testing.T) *tioneNotebookTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svtione.NewTioneNotebookResource()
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

	return &tioneNotebookTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *tioneNotebookTestContext) plan(t *testing.T, m svtione.TioneNotebookResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *tioneNotebookTestContext) state(t *testing.T, m svtione.TioneNotebookResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestTioneNotebookCreateSuccess verifies that Create sends the request
// fields and tracks the returned notebook id.
func TestTioneNotebookCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var captured *tionev20211111.CreateNotebookRequest
	patches.ApplyMethodFunc(tioneClient, "CreateNotebook", func(req *tionev20211111.CreateNotebookRequest) (*tionev20211111.CreateNotebookResponse, error) {
		captured = req

		return &tionev20211111.CreateNotebookResponse{Response: &tionev20211111.CreateNotebookResponseParams{
			Id:        tioneNotebookStr(tioneNotebookTestId),
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	stubTioneNotebookDescribe(patches, tioneClient, tioneNotebookTestDetail())

	model := tioneNotebookTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateNotebook request is nil")
	}
	if captured.Name == nil || *captured.Name != tioneNotebookTestName {
		t.Errorf("create request name = %v, want %q", captured.Name, tioneNotebookTestName)
	}
	if captured.ChargeType == nil || *captured.ChargeType != tioneNotebookTestChargeType {
		t.Errorf("create request charge_type = %v, want %q", captured.ChargeType, tioneNotebookTestChargeType)
	}
	if captured.ResourceConf == nil || captured.ResourceConf.InstanceType == nil || *captured.ResourceConf.InstanceType != tioneNotebookTestInstType {
		t.Errorf("create request resource_conf.instance_type = %v, want %q", captured.ResourceConf, tioneNotebookTestInstType)
	}
	if captured.LogEnable == nil || !*captured.LogEnable {
		t.Errorf("create request log_enable = %v, want true", captured.LogEnable)
	}
	if captured.DirectInternetAccess == nil || *captured.DirectInternetAccess {
		t.Errorf("create request direct_internet_access = %v, want false", captured.DirectInternetAccess)
	}
	if len(captured.Tags) != 1 || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != tioneNotebookTestTagKey {
		t.Errorf("create request tags = %v, want key %q", captured.Tags, tioneNotebookTestTagKey)
	}
	if len(captured.AdditionalCodeRepoIds) != 1 || captured.AdditionalCodeRepoIds[0] == nil || *captured.AdditionalCodeRepoIds[0] != tioneNotebookTestRepo {
		t.Errorf("create request additional_code_repo_ids = %v, want [%q]", captured.AdditionalCodeRepoIds, tioneNotebookTestRepo)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneNotebookModel(t, got)
}

// TestTioneNotebookCreateEmptyId verifies that Create fails loudly when the
// API returns no notebook id.
func TestTioneNotebookCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateNotebook", func(req *tionev20211111.CreateNotebookRequest) (*tionev20211111.CreateNotebookResponse, error) {
		return &tionev20211111.CreateNotebookResponse{Response: &tionev20211111.CreateNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneNotebookTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty notebook id")
	}
}

// TestTioneNotebookCreateApiError verifies API failures surface as errors.
func TestTioneNotebookCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "CreateNotebook", func(req *tionev20211111.CreateNotebookRequest) (*tionev20211111.CreateNotebookResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneNotebookTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestTioneNotebookCreateAppliesEnvs verifies that a create-time envs value
// (the create API has no such parameter) is applied with an immediate
// ModifyNotebook call right after the create.
func TestTioneNotebookCreateAppliesEnvs(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "CreateNotebook", func(req *tionev20211111.CreateNotebookRequest) (*tionev20211111.CreateNotebookResponse, error) {
		return &tionev20211111.CreateNotebookResponse{Response: &tionev20211111.CreateNotebookResponseParams{
			Id:        tioneNotebookStr(tioneNotebookTestId),
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	var capturedModify *tionev20211111.ModifyNotebookRequest
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebook", func(req *tionev20211111.ModifyNotebookRequest) (*tionev20211111.ModifyNotebookResponse, error) {
		capturedModify = req

		return &tionev20211111.ModifyNotebookResponse{Response: &tionev20211111.ModifyNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	stubTioneNotebookDescribe(patches, tioneClient, tioneNotebookTestDetail())

	model := tioneNotebookTestModel()
	model.Envs = types.SetValueMust(types.ObjectType{AttrTypes: tioneNotebookTestEnvVarAttrTypes()}, []attr.Value{
		types.ObjectValueMust(tioneNotebookTestEnvVarAttrTypes(), map[string]attr.Value{
			"name":       types.StringValue(tioneNotebookTestEnvName),
			"value":      types.StringValue(tioneNotebookTestEnvValue),
			"is_private": types.BoolNull(),
		}),
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if capturedModify == nil {
		t.Fatal("ModifyNotebook was not called to apply the create-time envs")
	}
	if capturedModify.Id == nil || *capturedModify.Id != tioneNotebookTestId {
		t.Errorf("modify request id = %v, want %q", capturedModify.Id, tioneNotebookTestId)
	}
	if len(capturedModify.Envs) != 1 || capturedModify.Envs[0].Name == nil || *capturedModify.Envs[0].Name != tioneNotebookTestEnvName {
		t.Errorf("modify request envs = %v, want name %q", capturedModify.Envs, tioneNotebookTestEnvName)
	}
}

// TestTioneNotebookReadSuccess verifies Read refreshes the fields the
// describe API reports.
func TestTioneNotebookReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var gotNotebookId string
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		if req.Id == nil {
			t.Errorf("expected the notebook id filter to be passed")
		} else {
			gotNotebookId = *req.Id
		}

		return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
			NotebookDetail: tioneNotebookTestDetail(),
			RequestId:      tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneNotebookTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotNotebookId != tioneNotebookTestId {
		t.Errorf("DescribeNotebook called with %q, want %q", gotNotebookId, tioneNotebookTestId)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneNotebookModel(t, got)
}

// TestTioneNotebookReadDetectsTagsDrift verifies a user-configurable
// collection is refreshed from the cloud: the state holds one tag, the cloud
// answers a different one, and Read records the cloud value so an
// out-of-band change shows up in the next plan.
func TestTioneNotebookReadDetectsTagsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		drifted := tioneNotebookTestDetail()
		drifted.Tags = []*tionev20211111.Tag{
			{TagKey: tioneNotebookStr(tioneNotebookTestTagKey), TagValue: tioneNotebookStr(tioneNotebookTestDriftTag)},
		}

		return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
			NotebookDetail: drifted,
			RequestId:      tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneNotebookTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtione.TioneNotebookResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Tags.IsNull() || len(got.Tags.Elements()) != 1 {
		t.Fatalf("tags = %v, want one element", got.Tags)
	}
	tag, ok := got.Tags.Elements()[0].(types.Object)
	if !ok {
		t.Fatalf("tags element is not an object value")
	}
	tagValue, ok := tag.Attributes()["tag_value"].(types.String)
	if !ok {
		t.Fatalf("tags element tag_value is not a string value")
	}
	if tagValue.ValueString() != tioneNotebookTestDriftTag {
		t.Errorf("tags tag_value = %q, want the cloud value %q", tagValue.ValueString(), tioneNotebookTestDriftTag)
	}
}

// TestTioneNotebookReadNotFound verifies that a describe answer without the
// notebook detail drops the resource from state (confirmed not-found).
func TestTioneNotebookReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	stubTioneNotebookDescribe(patches, tioneClient, nil)

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneNotebookTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the notebook is confirmed gone")
	}
}

// TestTioneNotebookReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state (only a CONFIRMED
// not-found may remove it).
func TestTioneNotebookReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, tioneNotebookTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestTioneNotebookUpdateSuccess verifies Update runs the Stop -> Start ->
// Modify choreography, sends the PLANNED value to the modify request and
// keeps every known planned value verbatim in the final state.
func TestTioneNotebookUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var order []string
	var capturedStop *tionev20211111.StopNotebookRequest
	var capturedStart *tionev20211111.StartNotebookRequest
	var capturedModify *tionev20211111.ModifyNotebookRequest

	patches.ApplyMethodFunc(tioneClient, "StopNotebook", func(req *tionev20211111.StopNotebookRequest) (*tionev20211111.StopNotebookResponse, error) {
		order = append(order, "StopNotebook")
		capturedStop = req

		return &tionev20211111.StopNotebookResponse{Response: &tionev20211111.StopNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(req *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		order = append(order, "StartNotebook")
		capturedStart = req

		return &tionev20211111.StartNotebookResponse{Response: &tionev20211111.StartNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebook", func(req *tionev20211111.ModifyNotebookRequest) (*tionev20211111.ModifyNotebookResponse, error) {
		order = append(order, "ModifyNotebook")
		capturedModify = req

		return &tionev20211111.ModifyNotebookResponse{Response: &tionev20211111.ModifyNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	// The describe stub reports a name DIFFERENT from the plan (the cloud
	// normalized it): a KNOWN planned value must stay verbatim in the final
	// state, never the diverging cloud value.
	normalized := tioneNotebookTestDetail()
	normalized.Name = tioneNotebookStr(tioneNotebookTestNormalized)
	stubTioneNotebookDescribe(patches, tioneClient, normalized)

	plannedModel := tioneNotebookTestModel()
	plannedModel.Name = types.StringValue(tioneNotebookTestRenamed)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, tioneNotebookTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if len(order) != 3 || order[0] != "StopNotebook" || order[1] != "StartNotebook" || order[2] != "ModifyNotebook" {
		t.Errorf("update choreography = %v, want [StopNotebook StartNotebook ModifyNotebook]", order)
	}
	if capturedStop == nil || capturedStop.Id == nil || *capturedStop.Id != tioneNotebookTestId {
		t.Errorf("stop request id = %v, want %q", capturedStop.Id, tioneNotebookTestId)
	}
	if capturedStart == nil || capturedStart.Id == nil || *capturedStart.Id != tioneNotebookTestId {
		t.Errorf("start request id = %v, want %q", capturedStart.Id, tioneNotebookTestId)
	}
	if capturedModify == nil || capturedModify.Id == nil || *capturedModify.Id != tioneNotebookTestId {
		t.Errorf("modify request id = %v, want %q", capturedModify.Id, tioneNotebookTestId)
	}
	if capturedModify.Name == nil || *capturedModify.Name != tioneNotebookTestRenamed {
		t.Errorf("modify request name = %v, want the planned %q", capturedModify.Name, tioneNotebookTestRenamed)
	}
	if len(capturedModify.Tags) != 1 || capturedModify.Tags[0].TagKey == nil || *capturedModify.Tags[0].TagKey != tioneNotebookTestTagKey {
		t.Errorf("modify request tags = %v, want key %q", capturedModify.Tags, tioneNotebookTestTagKey)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneNotebookTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), tioneNotebookTestId)
	}
	if got.Name.ValueString() != tioneNotebookTestRenamed {
		t.Errorf("name = %q, want the planned value %q (never the diverging cloud value)", got.Name.ValueString(), tioneNotebookTestRenamed)
	}
}

// TestTioneNotebookUpdateNoChangeSkipsWrite verifies that a plan equal to
// the state calls NO write API: no attribute covered by the update APIs
// changed, so the stop/start/modify calls would be pointless no-change
// requests.
func TestTioneNotebookUpdateNoChangeSkipsWrite(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	writeCalls := 0
	patches.ApplyMethodFunc(tioneClient, "StopNotebook", func(req *tionev20211111.StopNotebookRequest) (*tionev20211111.StopNotebookResponse, error) {
		writeCalls++

		return nil, fmt.Errorf("the stop API must not be called")
	})
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(req *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		writeCalls++

		return nil, fmt.Errorf("the start API must not be called")
	})
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebook", func(req *tionev20211111.ModifyNotebookRequest) (*tionev20211111.ModifyNotebookResponse, error) {
		writeCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	stubTioneNotebookDescribe(patches, tioneClient, tioneNotebookTestDetail())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, tioneNotebookTestModel()),
			State: ctx.state(t, tioneNotebookTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if writeCalls != 0 {
		t.Errorf("write APIs were called %d time(s) for a no-change plan", writeCalls)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneNotebookModel(t, got)
}

// TestTioneNotebookUpdateApiError verifies a modify failure surfaces as an
// error diagnostic.
func TestTioneNotebookUpdateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tioneClient, "StopNotebook", func(req *tionev20211111.StopNotebookRequest) (*tionev20211111.StopNotebookResponse, error) {
		return &tionev20211111.StopNotebookResponse{Response: &tionev20211111.StopNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "StartNotebook", func(req *tionev20211111.StartNotebookRequest) (*tionev20211111.StartNotebookResponse, error) {
		return &tionev20211111.StartNotebookResponse{Response: &tionev20211111.StartNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebook", func(req *tionev20211111.ModifyNotebookRequest) (*tionev20211111.ModifyNotebookResponse, error) {
		return nil, fmt.Errorf("modify failed")
	})

	plannedModel := tioneNotebookTestModel()
	plannedModel.Name = types.StringValue(tioneNotebookTestRenamed)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, tioneNotebookTestModel()),
		}, &updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update should fail on a modify API error")
	}
}

// TestTioneNotebookDeleteSuccess verifies Delete sends the delete request
// with the tracked id.
func TestTioneNotebookDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var captured *tionev20211111.DeleteNotebookRequest
	patches.ApplyMethodFunc(tioneClient, "DeleteNotebook", func(req *tionev20211111.DeleteNotebookRequest) (*tionev20211111.DeleteNotebookResponse, error) {
		captured = req

		return &tionev20211111.DeleteNotebookResponse{Response: &tionev20211111.DeleteNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, tioneNotebookTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteNotebook request is nil")
	}
	if captured.Id == nil || *captured.Id != tioneNotebookTestId {
		t.Errorf("delete request id = %v, want %q", captured.Id, tioneNotebookTestId)
	}
}
