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
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

const (
	tioneNotebookTestId                 = "nb-12345"
	tioneNotebookTestName               = "tf-example-notebook"
	tioneNotebookTestRenamedName        = "tf-example-notebook-renamed"
	tioneNotebookTestNormalizedName     = "tf-example-notebook-normalized"
	tioneNotebookTestChargeType         = "POSTPAID_BY_HOUR"
	tioneNotebookTestCpu                = int64(4000)
	tioneNotebookTestMemory             = int64(8192)
	tioneNotebookTestGpuType            = "T4"
	tioneNotebookTestInstanceType       = "TI.S.LARGE.POST"
	tioneNotebookTestVpcId              = "vpc-12345"
	tioneNotebookTestSubnetId           = "subnet-12345"
	tioneNotebookTestVolumeSourceType   = "CLOUD_SSD"
	tioneNotebookTestVolumeSizeInGB     = int64(50)
	tioneNotebookTestResourceGroupId    = "rg-12345"
	tioneNotebookTestTagKey             = "env"
	tioneNotebookTestTagValue           = "prod"
	tioneNotebookTestDriftedTagKey      = "team"
	tioneNotebookTestDriftedTagValue    = "infra"
	tioneNotebookTestDescription        = "created by terraform"
	tioneNotebookTestDriftedDescription = "drifted by cloud"
)

// tioneNotebookStr is the pointer helper for stub values.
func tioneNotebookStr(v string) *string { return &v }

// tioneNotebookUint64 is the pointer helper for uint64 stub values.
func tioneNotebookUint64(v uint64) *uint64 { return &v }

// tioneNotebookTestResourceConfObject builds the `resource_conf` object value.
func tioneNotebookTestResourceConfObject() types.Object {
	return types.ObjectValueMust(tioneNotebookResourceConfAttrTypes(), map[string]attr.Value{
		"cpu":           types.Int64Value(tioneNotebookTestCpu),
		"memory":        types.Int64Value(tioneNotebookTestMemory),
		"gpu":           types.Int64Null(),
		"gpu_type":      types.StringValue(tioneNotebookTestGpuType),
		"instance_type": types.StringValue(tioneNotebookTestInstanceType),
	})
}

// tioneNotebookTestTagsSet builds the `tags` set value.
func tioneNotebookTestTagsSet(key, value string) types.Set {
	return types.SetValueMust(tioneNotebookTagObjectType(), []attr.Value{
		types.ObjectValueMust(tioneNotebookTagAttrTypes(), map[string]attr.Value{
			"tag_key":   types.StringValue(key),
			"tag_value": types.StringValue(value),
		}),
	})
}

// tioneNotebookTestTimeouts builds a short user timeouts value for the wait
// path cases: the test verifies the code path is REACHED, never hard-waits
// the minute-scale default.
func tioneNotebookTestTimeouts(create string) resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(
		tioneNotebookTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue(create),
		},
	)}
}

// tioneNotebookTimeoutsAttrTypes mirrors the attribute types of the timeouts
// block declared by the resource schema (create stage only).
func tioneNotebookTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
	}
}

func tioneNotebookResourceConfAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"cpu":           types.Int64Type,
		"memory":        types.Int64Type,
		"gpu":           types.Int64Type,
		"gpu_type":      types.StringType,
		"instance_type": types.StringType,
	}
}

func tioneNotebookCFSConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":                types.StringType,
		"path":              types.StringType,
		"mount_type":        types.StringType,
		"protocol":          types.StringType,
		"is_preset_storage": types.BoolType,
	}
}

func tioneNotebookLogConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"logset_id": types.StringType,
		"topic_id":  types.StringType,
	}
}

func tioneNotebookTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tag_key":   types.StringType,
		"tag_value": types.StringType,
	}
}

func tioneNotebookTagObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: tioneNotebookTagAttrTypes()}
}

func tioneNotebookGooseFSAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":            types.StringType,
		"type":          types.StringType,
		"path":          types.StringType,
		"name_space":    types.StringType,
		"mount_options": types.StringType,
		"fuse_options":  types.StringType,
	}
}

func tioneNotebookDataSetConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id": types.StringType,
	}
}

func tioneNotebookCosPathInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"bucket":       types.StringType,
		"region":       types.StringType,
		"paths":        types.SetType{ElemType: types.StringType},
		"mount_params": types.StringType,
	}
}

func tioneNotebookHDFSConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":   types.StringType,
		"path": types.StringType,
	}
}

func tioneNotebookCFSTurboAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":   types.StringType,
		"path": types.StringType,
	}
}

func tioneNotebookLocalDiskAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"instance_id": types.StringType,
		"local_path":  types.StringType,
	}
}

func tioneNotebookCBSConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"volume_size_in_gb": types.Int64Type,
	}
}

func tioneNotebookHostPathAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"path": types.StringType,
	}
}

func tioneNotebookPublicDataSourceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"data_source_id": types.StringType,
		"sub_path":       types.StringType,
	}
}

func tioneNotebookDataConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"mapping_path":       types.StringType,
		"data_source_usage":  types.StringType,
		"data_source_type":   types.StringType,
		"data_set_source":    types.ObjectType{AttrTypes: tioneNotebookDataSetConfigAttrTypes()},
		"cos_source":         types.ObjectType{AttrTypes: tioneNotebookCosPathInfoAttrTypes()},
		"cfs_source":         types.ObjectType{AttrTypes: tioneNotebookCFSConfigAttrTypes()},
		"hdfs_source":        types.ObjectType{AttrTypes: tioneNotebookHDFSConfigAttrTypes()},
		"goosefs_source":     types.ObjectType{AttrTypes: tioneNotebookGooseFSAttrTypes()},
		"cfs_turbo_source":   types.ObjectType{AttrTypes: tioneNotebookCFSTurboAttrTypes()},
		"local_disk_source":  types.ObjectType{AttrTypes: tioneNotebookLocalDiskAttrTypes()},
		"cbs_source":         types.ObjectType{AttrTypes: tioneNotebookCBSConfigAttrTypes()},
		"host_path_source":   types.ObjectType{AttrTypes: tioneNotebookHostPathAttrTypes()},
		"public_data_source": types.ObjectType{AttrTypes: tioneNotebookPublicDataSourceAttrTypes()},
		"read_only":          types.BoolType,
	}
}

func tioneNotebookDataConfigObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: tioneNotebookDataConfigAttrTypes()}
}

func tioneNotebookImageSecretAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key_id":    types.StringType,
		"username":  types.StringType,
		"password":  types.StringType,
		"secret_id": types.StringType,
	}
}

func tioneNotebookImageInfoAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"image_type":             types.StringType,
		"image_url":              types.StringType,
		"registry_region":        types.StringType,
		"registry_id":            types.StringType,
		"allow_save_all_content": types.BoolType,
		"image_name":             types.StringType,
		"support_data_pipeline":  types.BoolType,
		"image_secret":           types.ObjectType{AttrTypes: tioneNotebookImageSecretAttrTypes()},
	}
}

func tioneNotebookSSHConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":     types.BoolType,
		"public_key": types.StringType,
		"port":       types.Int64Type,
	}
}

func tioneNotebookResourceSupplyAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"supply_type":  types.StringType,
		"cluster_type": types.StringType,
	}
}

// tioneNotebookTestModel builds the terraform model used for plan/state.
// Every unset attribute carries an EXPLICIT TYPED null value.
func tioneNotebookTestModel() svtione.TioneNotebookResourceModel {
	return svtione.TioneNotebookResourceModel{
		Id:                      types.StringValue(tioneNotebookTestId),
		Name:                    types.StringValue(tioneNotebookTestName),
		ChargeType:              types.StringValue(tioneNotebookTestChargeType),
		ResourceConf:            tioneNotebookTestResourceConfObject(),
		LogEnable:               types.BoolValue(true),
		RootAccess:              types.BoolValue(true),
		AutoStopping:            types.BoolValue(true),
		DirectInternetAccess:    types.BoolValue(true),
		TiProjectId:             types.StringNull(),
		ResourceGroupId:         types.StringNull(),
		VpcId:                   types.StringValue(tioneNotebookTestVpcId),
		SubnetId:                types.StringValue(tioneNotebookTestSubnetId),
		VolumeSourceType:        types.StringValue(tioneNotebookTestVolumeSourceType),
		VolumeSizeInGB:          types.Int64Value(tioneNotebookTestVolumeSizeInGB),
		VolumeSourceCFS:         types.ObjectNull(tioneNotebookCFSConfigAttrTypes()),
		LogConfig:               types.ObjectNull(tioneNotebookLogConfigAttrTypes()),
		LifecycleScriptId:       types.StringNull(),
		DefaultCodeRepoId:       types.StringNull(),
		AdditionalCodeRepoIds:   types.SetNull(types.StringType),
		AutomaticStopTime:       types.Int64Null(),
		Tags:                    tioneNotebookTestTagsSet(tioneNotebookTestTagKey, tioneNotebookTestTagValue),
		DataConfigs:             types.SetNull(tioneNotebookDataConfigObjectType()),
		ImageInfo:               types.ObjectNull(tioneNotebookImageInfoAttrTypes()),
		ImageType:               types.StringNull(),
		SSHConfig:               types.ObjectNull(tioneNotebookSSHConfigAttrTypes()),
		VolumeSourceGooseFS:     types.ObjectNull(tioneNotebookGooseFSAttrTypes()),
		Description:             types.StringValue(tioneNotebookTestDescription),
		ResourceSupplyAttribute: types.ObjectNull(tioneNotebookResourceSupplyAttrTypes()),
		Queues:                  types.SetNull(types.StringType),
		Timeouts:                tioneNotebookTestTimeouts("5s"),
	}
}

// tioneNotebookTestUnknownComputed marks the attributes the framework plans
// as unknown (MarkComputedNilsAsUnknown) on a create / update: the
// config-omitted Optional+Computed values. The apply path must resolve each
// of them from the read-back.
func tioneNotebookTestUnknownComputed(m svtione.TioneNotebookResourceModel) svtione.TioneNotebookResourceModel {
	m.ResourceGroupId = types.StringUnknown()
	m.LogConfig = types.ObjectUnknown(tioneNotebookLogConfigAttrTypes())
	m.LifecycleScriptId = types.StringUnknown()
	m.DefaultCodeRepoId = types.StringUnknown()
	m.AdditionalCodeRepoIds = types.SetUnknown(types.StringType)
	m.AutomaticStopTime = types.Int64Unknown()
	m.DataConfigs = types.SetUnknown(tioneNotebookDataConfigObjectType())
	m.ImageInfo = types.ObjectUnknown(tioneNotebookImageInfoAttrTypes())
	m.ImageType = types.StringUnknown()
	m.SSHConfig = types.ObjectUnknown(tioneNotebookSSHConfigAttrTypes())
	m.VolumeSourceGooseFS = types.ObjectUnknown(tioneNotebookGooseFSAttrTypes())

	return m
}

// tioneNotebookTestDetail builds the DescribeNotebook response detail.
func tioneNotebookTestDetail() *tionev20211111.NotebookDetail {
	return &tionev20211111.NotebookDetail{
		Id:         tioneNotebookStr(tioneNotebookTestId),
		Name:       tioneNotebookStr(tioneNotebookTestName),
		ChargeType: tioneNotebookStr(tioneNotebookTestChargeType),
		ResourceConf: &tionev20211111.ResourceConf{
			Cpu:          tioneNotebookUint64(uint64(tioneNotebookTestCpu)),
			Memory:       tioneNotebookUint64(uint64(tioneNotebookTestMemory)),
			GpuType:      tioneNotebookStr(tioneNotebookTestGpuType),
			InstanceType: tioneNotebookStr(tioneNotebookTestInstanceType),
		},
		LogEnable:            func() *bool { v := true; return &v }(),
		RootAccess:           func() *bool { v := true; return &v }(),
		AutoStopping:         func() *bool { v := true; return &v }(),
		DirectInternetAccess: func() *bool { v := true; return &v }(),
		ResourceGroupId:      tioneNotebookStr(tioneNotebookTestResourceGroupId),
		VpcId:                tioneNotebookStr(tioneNotebookTestVpcId),
		SubnetId:             tioneNotebookStr(tioneNotebookTestSubnetId),
		VolumeSourceType:     tioneNotebookStr(tioneNotebookTestVolumeSourceType),
		VolumeSizeInGB:       tioneNotebookUint64(uint64(tioneNotebookTestVolumeSizeInGB)),
		Status:               tioneNotebookStr("Running"),
		Tags: []*tionev20211111.Tag{
			{TagKey: tioneNotebookStr(tioneNotebookTestTagKey), TagValue: tioneNotebookStr(tioneNotebookTestTagValue)},
		},
		Description: tioneNotebookStr(tioneNotebookTestDescription),
	}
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

// patchTioneNotebookSdkClient stubs the versioned client accessor and
// returns the mock SDK client whose methods the test patches next (the
// two-level mode).
func patchTioneNotebookSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tionev20211111.Client {
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	return tioneClient
}

// stubTioneNotebookDescribe stubs DescribeNotebook with a fixed detail. The
// Running status makes the async create wait finish on the first poll.
func stubTioneNotebookDescribe(patches *gomonkey.Patches, tioneClient *tionev20211111.Client, detail *tionev20211111.NotebookDetail) {
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebook", func(req *tionev20211111.DescribeNotebookRequest) (*tionev20211111.DescribeNotebookResponse, error) {
		return &tionev20211111.DescribeNotebookResponse{Response: &tionev20211111.DescribeNotebookResponseParams{
			NotebookDetail: detail,
			RequestId:      tioneNotebookStr("fake-request-id"),
		}}, nil
	})
}

// assertTioneNotebookModel asserts the identity, the configurable fields and
// the read-back fields.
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
	if m.VpcId.ValueString() != tioneNotebookTestVpcId {
		t.Errorf("vpc_id = %q, want %q", m.VpcId.ValueString(), tioneNotebookTestVpcId)
	}
	if m.SubnetId.ValueString() != tioneNotebookTestSubnetId {
		t.Errorf("subnet_id = %q, want %q", m.SubnetId.ValueString(), tioneNotebookTestSubnetId)
	}
	if m.VolumeSourceType.ValueString() != tioneNotebookTestVolumeSourceType {
		t.Errorf("volume_source_type = %q, want %q", m.VolumeSourceType.ValueString(), tioneNotebookTestVolumeSourceType)
	}
	if m.VolumeSizeInGB.ValueInt64() != tioneNotebookTestVolumeSizeInGB {
		t.Errorf("volume_size_in_gb = %d, want %d", m.VolumeSizeInGB.ValueInt64(), tioneNotebookTestVolumeSizeInGB)
	}
	if m.ResourceGroupId.ValueString() != tioneNotebookTestResourceGroupId {
		t.Errorf("resource_group_id = %q, want the cloud value %q (planned unknown)", m.ResourceGroupId.ValueString(), tioneNotebookTestResourceGroupId)
	}

	if m.ResourceConf.IsNull() || m.ResourceConf.IsUnknown() {
		t.Fatalf("resource_conf = %v, want an object", m.ResourceConf)
	}
	var resourceConf struct {
		Cpu          types.Int64  `tfsdk:"cpu"`
		Memory       types.Int64  `tfsdk:"memory"`
		Gpu          types.Int64  `tfsdk:"gpu"`
		GpuType      types.String `tfsdk:"gpu_type"`
		InstanceType types.String `tfsdk:"instance_type"`
	}
	if diags := m.ResourceConf.As(context.Background(), &resourceConf, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("resource_conf: %v", diags.Errors())
	}
	if resourceConf.Cpu.ValueInt64() != tioneNotebookTestCpu {
		t.Errorf("resource_conf.cpu = %d, want %d", resourceConf.Cpu.ValueInt64(), tioneNotebookTestCpu)
	}
	if resourceConf.InstanceType.ValueString() != tioneNotebookTestInstanceType {
		t.Errorf("resource_conf.instance_type = %q, want %q", resourceConf.InstanceType.ValueString(), tioneNotebookTestInstanceType)
	}

	var tags []svtione2TagModel
	if diags := m.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagKey.ValueString() != tioneNotebookTestTagKey || tags[0].TagValue.ValueString() != tioneNotebookTestTagValue {
		t.Errorf("tags = %v, want [%q=%q]", tags, tioneNotebookTestTagKey, tioneNotebookTestTagValue)
	}

	if m.Description.ValueString() != tioneNotebookTestDescription {
		t.Errorf("description = %q, want %q", m.Description.ValueString(), tioneNotebookTestDescription)
	}
}

// svtione2TagModel mirrors the tag sub model for ElementsAs decoding.
type svtione2TagModel struct {
	TagKey   types.String `tfsdk:"tag_key"`
	TagValue types.String `tfsdk:"tag_value"`
}

// svtioneDataConfigModel mirrors the data config sub model for ElementsAs
// decoding (the full field set is required by non-partial decoding).
type svtioneDataConfigModel struct {
	MappingPath      types.String `tfsdk:"mapping_path"`
	DataSourceUsage  types.String `tfsdk:"data_source_usage"`
	DataSourceType   types.String `tfsdk:"data_source_type"`
	DataSetSource    types.Object `tfsdk:"data_set_source"`
	COSSource        types.Object `tfsdk:"cos_source"`
	CFSSource        types.Object `tfsdk:"cfs_source"`
	HDFSSource       types.Object `tfsdk:"hdfs_source"`
	GooseFSSource    types.Object `tfsdk:"goosefs_source"`
	CFSTurboSource   types.Object `tfsdk:"cfs_turbo_source"`
	LocalDiskSource  types.Object `tfsdk:"local_disk_source"`
	CBSSource        types.Object `tfsdk:"cbs_source"`
	HostPathSource   types.Object `tfsdk:"host_path_source"`
	PublicDataSource types.Object `tfsdk:"public_data_source"`
	ReadOnly         types.Bool   `tfsdk:"read_only"`
}

// svtioneImageInfoModel mirrors the image info sub model for As decoding
// (the full field set is required by non-partial decoding).
type svtioneImageInfoModel struct {
	ImageType           types.String `tfsdk:"image_type"`
	ImageUrl            types.String `tfsdk:"image_url"`
	RegistryRegion      types.String `tfsdk:"registry_region"`
	RegistryId          types.String `tfsdk:"registry_id"`
	AllowSaveAllContent types.Bool   `tfsdk:"allow_save_all_content"`
	ImageName           types.String `tfsdk:"image_name"`
	SupportDataPipeline types.Bool   `tfsdk:"support_data_pipeline"`
	ImageSecret         types.Object `tfsdk:"image_secret"`
}

// TestTioneNotebookCreateSuccess verifies that Create sends all request
// fields, tracks the returned notebook id, waits for the running status and
// refreshes the state.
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

	model := tioneNotebookTestUnknownComputed(tioneNotebookTestModel())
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
	if captured.VpcId == nil || *captured.VpcId != tioneNotebookTestVpcId {
		t.Errorf("create request vpc_id = %v, want %q", captured.VpcId, tioneNotebookTestVpcId)
	}
	if captured.SubnetId == nil || *captured.SubnetId != tioneNotebookTestSubnetId {
		t.Errorf("create request subnet_id = %v, want %q", captured.SubnetId, tioneNotebookTestSubnetId)
	}
	if captured.VolumeSourceType == nil || *captured.VolumeSourceType != tioneNotebookTestVolumeSourceType {
		t.Errorf("create request volume_source_type = %v, want %q", captured.VolumeSourceType, tioneNotebookTestVolumeSourceType)
	}
	if captured.VolumeSizeInGB == nil || *captured.VolumeSizeInGB != uint64(tioneNotebookTestVolumeSizeInGB) {
		t.Errorf("create request volume_size_in_gb = %v, want %d", captured.VolumeSizeInGB, tioneNotebookTestVolumeSizeInGB)
	}
	if captured.LogEnable == nil || !*captured.LogEnable {
		t.Errorf("create request log_enable = %v, want true", captured.LogEnable)
	}
	if captured.ResourceConf == nil || captured.ResourceConf.Cpu == nil || *captured.ResourceConf.Cpu != uint64(tioneNotebookTestCpu) {
		t.Errorf("create request resource_conf.cpu = %v, want %d", captured.ResourceConf, tioneNotebookTestCpu)
	}
	if len(captured.Tags) != 1 || captured.Tags[0] == nil || captured.Tags[0].TagKey == nil || *captured.Tags[0].TagKey != tioneNotebookTestTagKey {
		t.Errorf("create request tags = %v, want [%q]", captured.Tags, tioneNotebookTestTagKey)
	}
	if captured.LogConfig != nil {
		t.Errorf("create request log_config = %v, want nil (omitted from the config)", captured.LogConfig)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertTioneNotebookModel(t, got)
}

// TestTioneNotebookCreateOmittedTagsAdoptsCloud verifies the Optional+Computed
// shape of tags: when the config omits them the plan is unknown, the create
// request carries none, and the state adopts the cloud value.
func TestTioneNotebookCreateOmittedTagsAdoptsCloud(t *testing.T) {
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

	model := tioneNotebookTestUnknownComputed(tioneNotebookTestModel())
	model.Tags = types.SetUnknown(tioneNotebookTagObjectType())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateNotebook request is nil")
	}
	if len(captured.Tags) != 0 {
		t.Errorf("create request tags = %v, want none (omitted from the config)", captured.Tags)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	var tags []svtione2TagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagKey.ValueString() != tioneNotebookTestTagKey || tags[0].TagValue.ValueString() != tioneNotebookTestTagValue {
		t.Errorf("tags = %v, want the cloud value [%q=%q] (planned unknown)", tags, tioneNotebookTestTagKey, tioneNotebookTestTagValue)
	}
}

// TestTioneNotebookCreateCloudOmittedSubSources verifies the create
// read-back when the cloud returns a data config without cfs_turbo_source
// and an image info without image_secret: the previous values are null
// (planned unknown), so the read-back must not leak untyped null objects
// into the state ("Value Conversion Error ... with 0 attributes").
func TestTioneNotebookCreateCloudOmittedSubSources(t *testing.T) {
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

	detail := tioneNotebookTestDetail()
	detail.DataConfigs = []*tionev20211111.DataConfig{
		{
			MappingPath:    tioneNotebookStr("/mnt/data"),
			DataSourceType: tioneNotebookStr("CFS"),
		},
	}
	detail.ImageInfo = &tionev20211111.ImageInfo{
		ImageType: tioneNotebookStr("TCR"),
		ImageUrl:  tioneNotebookStr("registry.example.com/tione/notebook:latest"),
	}
	stubTioneNotebookDescribe(patches, tioneClient, detail)

	model := tioneNotebookTestUnknownComputed(tioneNotebookTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svtione.TioneNotebookResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var dataConfigs []svtioneDataConfigModel
	if diags := got.DataConfigs.ElementsAs(context.Background(), &dataConfigs, false); diags.HasError() {
		t.Fatalf("data_configs: %v", diags.Errors())
	}
	if len(dataConfigs) != 1 {
		t.Fatalf("data_configs = %v, want one element", got.DataConfigs)
	}
	if !dataConfigs[0].CFSTurboSource.IsNull() {
		t.Errorf("data_configs[0].cfs_turbo_source = %v, want null (omitted by the cloud)", dataConfigs[0].CFSTurboSource)
	}

	var imageInfo svtioneImageInfoModel
	if diags := got.ImageInfo.As(context.Background(), &imageInfo, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("image_info: %v", diags.Errors())
	}
	if imageInfo.ImageType.ValueString() != "TCR" {
		t.Errorf("image_info.image_type = %q, want the cloud value %q", imageInfo.ImageType.ValueString(), "TCR")
	}
	if !imageInfo.ImageSecret.IsNull() {
		t.Errorf("image_info.image_secret = %v, want null (omitted by the cloud)", imageInfo.ImageSecret)
	}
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

// TestTioneNotebookCreateWaitTimeout verifies that a notebook which never
// reaches the running status ends the apply with an error once the (short)
// user timeout elapses.
func TestTioneNotebookCreateWaitTimeout(t *testing.T) {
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
	creating := tioneNotebookTestDetail()
	creating.Status = tioneNotebookStr("Creating")
	stubTioneNotebookDescribe(patches, tioneClient, creating)

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, tioneNotebookTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, tioneNotebookTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the notebook never reaches the running status")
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

// TestTioneNotebookReadSuccess verifies Read refreshes the cloud-owned
// fields.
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
// collection is refreshed from the cloud: the state holds [env=prod], the
// cloud now answers [team=infra], and Read must record the cloud value so a
// change made outside Terraform shows up in the next plan.
func TestTioneNotebookReadDetectsTagsDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	drifted := tioneNotebookTestDetail()
	drifted.Tags = []*tionev20211111.Tag{
		{TagKey: tioneNotebookStr(tioneNotebookTestDriftedTagKey), TagValue: tioneNotebookStr(tioneNotebookTestDriftedTagValue)},
	}
	stubTioneNotebookDescribe(patches, tioneClient, drifted)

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

	var tags []svtione2TagModel
	if diags := got.Tags.ElementsAs(context.Background(), &tags, false); diags.HasError() {
		t.Fatalf("tags: %v", diags.Errors())
	}
	if len(tags) != 1 || tags[0].TagKey.ValueString() != tioneNotebookTestDriftedTagKey || tags[0].TagValue.ValueString() != tioneNotebookTestDriftedTagValue {
		t.Errorf("tags = %v, want the cloud value [%q=%q]", tags, tioneNotebookTestDriftedTagKey, tioneNotebookTestDriftedTagValue)
	}
}

// TestTioneNotebookReadDetectsDescriptionDrift verifies a user-configurable
// scalar is refreshed from the cloud truth.
func TestTioneNotebookReadDetectsDescriptionDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)
	drifted := tioneNotebookTestDetail()
	drifted.Description = tioneNotebookStr(tioneNotebookTestDriftedDescription)
	stubTioneNotebookDescribe(patches, tioneClient, drifted)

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
	if got.Description.ValueString() != tioneNotebookTestDriftedDescription {
		t.Errorf("description = %q, want the cloud value %q", got.Description.ValueString(), tioneNotebookTestDriftedDescription)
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
// error diagnostic and keeps the resource in state.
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

// TestTioneNotebookUpdateSuccess verifies Update sends the PLANNED value to
// the modify request, keeps every KNOWN planned value verbatim and resolves
// the UNKNOWN Computed values from the read-back. The describe stub reports
// a name DIFFERENT from the plan (the cloud normalized it); the state must
// keep the planned name.
func TestTioneNotebookUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	var captured *tionev20211111.ModifyNotebookRequest
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebook", func(req *tionev20211111.ModifyNotebookRequest) (*tionev20211111.ModifyNotebookResponse, error) {
		captured = req

		return &tionev20211111.ModifyNotebookResponse{Response: &tionev20211111.ModifyNotebookResponseParams{
			RequestId: tioneNotebookStr("fake-request-id"),
		}}, nil
	})
	normalized := tioneNotebookTestDetail()
	normalized.Name = tioneNotebookStr(tioneNotebookTestNormalizedName)
	stubTioneNotebookDescribe(patches, tioneClient, normalized)

	plannedModel := tioneNotebookTestUnknownComputed(tioneNotebookTestModel())
	plannedModel.Name = types.StringValue(tioneNotebookTestRenamedName)

	// The prior state carries the value read back by the PREVIOUS apply, so
	// the planned-unknown attribute resolves to it through the effective
	// plan (the keep semantics of the upsert-style modify API).
	priorState := tioneNotebookTestModel()
	priorState.ResourceGroupId = types.StringValue(tioneNotebookTestResourceGroupId)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, priorState)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, priorState),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("ModifyNotebook request is nil")
	}
	if captured.Id == nil || *captured.Id != tioneNotebookTestId {
		t.Errorf("update request id = %v, want %q", captured.Id, tioneNotebookTestId)
	}
	if captured.Name == nil || *captured.Name != tioneNotebookTestRenamedName {
		t.Errorf("update request name = %v, want the planned %q", captured.Name, tioneNotebookTestRenamedName)
	}
	if captured.ChargeType == nil || *captured.ChargeType != tioneNotebookTestChargeType {
		t.Errorf("update request charge_type = %v, want %q", captured.ChargeType, tioneNotebookTestChargeType)
	}
	if captured.VpcId == nil || *captured.VpcId != tioneNotebookTestVpcId {
		t.Errorf("update request vpc_id = %v, want the unchanged %q", captured.VpcId, tioneNotebookTestVpcId)
	}
	if captured.SubnetId == nil || *captured.SubnetId != tioneNotebookTestSubnetId {
		t.Errorf("update request subnet_id = %v, want the unchanged %q", captured.SubnetId, tioneNotebookTestSubnetId)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != tioneNotebookTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), tioneNotebookTestId)
	}
	if got.Name.ValueString() != tioneNotebookTestRenamedName {
		t.Errorf("name = %q, want the planned value %q (never the diverging cloud value)", got.Name.ValueString(), tioneNotebookTestRenamedName)
	}
	if got.ResourceGroupId.ValueString() != tioneNotebookTestResourceGroupId {
		t.Errorf("resource_group_id = %q, want the read-back value %q (planned unknown)", got.ResourceGroupId.ValueString(), tioneNotebookTestResourceGroupId)
	}
	if got.Description.ValueString() != tioneNotebookTestDescription {
		t.Errorf("description = %q, want the planned value %q", got.Description.ValueString(), tioneNotebookTestDescription)
	}
}

// TestTioneNotebookUpdateTimeoutsOnly verifies that a plan differing from
// the state in the `timeouts` block alone calls NO write API.
func TestTioneNotebookUpdateTimeoutsOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newTioneNotebookTestContext(t)
	tioneClient := patchTioneNotebookSdkClient(patches, ctx.client)

	modifyCalls := 0
	patches.ApplyMethodFunc(tioneClient, "ModifyNotebook", func(req *tionev20211111.ModifyNotebookRequest) (*tionev20211111.ModifyNotebookResponse, error) {
		modifyCalls++

		return nil, fmt.Errorf("the modify API must not be called")
	})
	stubTioneNotebookDescribe(patches, tioneClient, tioneNotebookTestDetail())

	// Computed and config-omitted Optional+Computed values are planned
	// unknown whenever the plan changes; the unknown values are NOT changes
	// and must not trigger the modify API.
	plannedModel := tioneNotebookTestUnknownComputed(tioneNotebookTestModel())
	plannedModel.Timeouts = tioneNotebookTestTimeouts("7s")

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
	if modifyCalls != 0 {
		t.Errorf("ModifyNotebook was called %d time(s) for a timeouts-only change", modifyCalls)
	}

	var got svtione.TioneNotebookResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Name.ValueString() != tioneNotebookTestName {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), tioneNotebookTestName)
	}
}

// TestTioneNotebookDeleteSuccess verifies Delete sends the delete request
// with the tracked id. DeleteNotebook is synchronous, so no wait follows.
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
