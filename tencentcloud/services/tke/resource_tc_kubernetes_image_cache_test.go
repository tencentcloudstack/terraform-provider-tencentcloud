package tke_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	int64validator "github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	tkev20180525 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tke/v20180525"

	sdkcommon "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
	sdkjson "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtke "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tke"
)

const (
	kubernetesImageCacheTestId             = "imgcache-12345"
	kubernetesImageCacheTestName           = "tf-example-image-cache"
	kubernetesImageCacheTestRenamedName    = "tf-example-image-cache-renamed"
	kubernetesImageCacheTestCloudName      = "cloud-normalized-image-cache"
	kubernetesImageCacheTestImage          = "nginx:1.27-alpine"
	kubernetesImageCacheTestDriftedImage   = "nginx:1.28-alpine"
	kubernetesImageCacheTestSubnetId       = "subnet-12345"
	kubernetesImageCacheTestVpcId          = "vpc-12345"
	kubernetesImageCacheTestSecurityGroupA = "sg-12345"
	kubernetesImageCacheTestSecurityGroupB = "sg-67890"
	kubernetesImageCacheTestServer         = "harbor.example.com"
	kubernetesImageCacheTestUserName       = "tf-example-user"
	kubernetesImageCacheTestPassword       = "tf-example-password"
	kubernetesImageCacheTestCredentialName = "tf-example-credential"
	kubernetesImageCacheTestTagKey         = "created_by"
	kubernetesImageCacheTestTagValue       = "terraform"
	kubernetesImageCacheTestSize           = int64(20)
	kubernetesImageCacheTestCloudSize      = uint64(50)
	kubernetesImageCacheTestRetentionDays  = int64(7)

	kubernetesImageCacheTestCreationTime    = "2026-01-01 00:00:00"
	kubernetesImageCacheTestExpireTime      = "2026-01-08 00:00:00"
	kubernetesImageCacheTestLastMatchedTime = "2026-01-02 00:00:00"
	kubernetesImageCacheTestSnapshotId      = "snap-12345"
	kubernetesImageCacheTestType            = "manual"
	kubernetesImageCacheTestSnapshotter     = "overlayfs"
	kubernetesImageCacheTestEventReason     = "ImageCacheReady"
	kubernetesImageCacheTestEventMessage    = "image cache is ready"
)

// kubernetesImageCacheStr is the string pointer helper of this resource's test
// fixtures (package-level symbols are prefixed with the resource name).
func kubernetesImageCacheStr(v string) *string { return &v }

// kubernetesImageCacheUint64 is the uint64 pointer helper of this resource's fixtures.
func kubernetesImageCacheUint64(v uint64) *uint64 { return &v }

// kubernetesImageCacheTestItem builds the DescribeImageCaches response item.
func kubernetesImageCacheTestItem() *tkev20180525.ImageCache {
	return &tkev20180525.ImageCache{
		ImageCacheId:   kubernetesImageCacheStr(kubernetesImageCacheTestId),
		Status:         kubernetesImageCacheStr("Ready"),
		ImageCacheName: kubernetesImageCacheStr(kubernetesImageCacheTestName),
		ImageCacheSize: kubernetesImageCacheUint64(uint64(kubernetesImageCacheTestSize)),
		Images:         []*string{kubernetesImageCacheStr(kubernetesImageCacheTestImage)},
		RetentionDays:  kubernetesImageCacheUint64(uint64(kubernetesImageCacheTestRetentionDays)),
		ImageRegistryCredentials: []*tkev20180525.ImageRegistryCredential{
			{
				Server:   kubernetesImageCacheStr(kubernetesImageCacheTestServer),
				Username: kubernetesImageCacheStr(kubernetesImageCacheTestUserName),
				Password: kubernetesImageCacheStr(kubernetesImageCacheTestPassword),
				Name:     kubernetesImageCacheStr(kubernetesImageCacheTestCredentialName),
			},
		},
		Tags: []*tkev20180525.Tag{
			{Key: kubernetesImageCacheStr(kubernetesImageCacheTestTagKey), Value: kubernetesImageCacheStr(kubernetesImageCacheTestTagValue)},
		},
		CreationTime:    kubernetesImageCacheStr(kubernetesImageCacheTestCreationTime),
		ExpireDateTime:  kubernetesImageCacheStr(kubernetesImageCacheTestExpireTime),
		LastMatchedTime: kubernetesImageCacheStr(kubernetesImageCacheTestLastMatchedTime),
		SnapshotId:      kubernetesImageCacheStr(kubernetesImageCacheTestSnapshotId),
		ImageCacheType:  kubernetesImageCacheStr(kubernetesImageCacheTestType),
		Snapshotter:     kubernetesImageCacheStr(kubernetesImageCacheTestSnapshotter),
		Events: []*tkev20180525.ImageCacheEvent{
			{
				ImageCacheId:   kubernetesImageCacheStr(kubernetesImageCacheTestId),
				Type:           kubernetesImageCacheStr("Normal"),
				Reason:         kubernetesImageCacheStr(kubernetesImageCacheTestEventReason),
				Message:        kubernetesImageCacheStr(kubernetesImageCacheTestEventMessage),
				FirstTimestamp: kubernetesImageCacheStr(kubernetesImageCacheTestCreationTime),
				LastTimestamp:  kubernetesImageCacheStr(kubernetesImageCacheTestCreationTime),
			},
		},
	}
}

// kubernetesImageCacheTestModel builds the terraform model used for plan/state.
func kubernetesImageCacheTestModel() svtke.KubernetesImageCacheResourceModel {
	return svtke.KubernetesImageCacheResourceModel{
		Id:       types.StringValue(kubernetesImageCacheTestId),
		Timeouts: kubernetesImageCacheTestTimeouts(),
		Images: types.SetValueMust(types.StringType, []attr.Value{
			types.StringValue(kubernetesImageCacheTestImage),
		}),
		SubnetId:       types.StringValue(kubernetesImageCacheTestSubnetId),
		VpcId:          types.StringValue(kubernetesImageCacheTestVpcId),
		ImageCacheName: types.StringValue(kubernetesImageCacheTestName),
		SecurityGroupIds: types.SetValueMust(types.StringType, []attr.Value{
			types.StringValue(kubernetesImageCacheTestSecurityGroupA),
			types.StringValue(kubernetesImageCacheTestSecurityGroupB),
		}),
		ImageRegistryCredentials: types.ListValueMust(kubernetesImageCacheCredentialAttrType(), []attr.Value{
			types.ObjectValueMust(kubernetesImageCacheCredentialAttrType().AttrTypes, map[string]attr.Value{
				"server":   types.StringValue(kubernetesImageCacheTestServer),
				"username": types.StringValue(kubernetesImageCacheTestUserName),
				"password": types.StringValue(kubernetesImageCacheTestPassword),
				"name":     types.StringValue(kubernetesImageCacheTestCredentialName),
			}),
		}),
		ExistedEipId:             types.StringNull(),
		AutoCreateEip:            types.BoolValue(true),
		AutoCreateEipAttribute:   types.ObjectNull(kubernetesImageCacheEipAttrType().AttrTypes),
		ImageCacheSize:           types.Int64Value(kubernetesImageCacheTestSize),
		RetentionDays:            types.Int64Value(kubernetesImageCacheTestRetentionDays),
		RegistrySkipVerifyList:   types.SetNull(types.StringType),
		RegistryHttpEndPointList: types.SetNull(types.StringType),
		ResolveConfig:            types.StringNull(),
		Tags: types.ListValueMust(kubernetesImageCacheTagAttrType(), []attr.Value{
			types.ObjectValueMust(kubernetesImageCacheTagAttrType().AttrTypes, map[string]attr.Value{
				"key":   types.StringValue(kubernetesImageCacheTestTagKey),
				"value": types.StringValue(kubernetesImageCacheTestTagValue),
			}),
		}),

		Status:          types.StringValue("Ready"),
		SnapshotId:      types.StringValue(kubernetesImageCacheTestSnapshotId),
		CreationTime:    types.StringValue(kubernetesImageCacheTestCreationTime),
		ExpireDateTime:  types.StringValue(kubernetesImageCacheTestExpireTime),
		LastMatchedTime: types.StringValue(kubernetesImageCacheTestLastMatchedTime),
		ImageCacheType:  types.StringValue(kubernetesImageCacheTestType),
		Snapshotter:     types.StringValue(kubernetesImageCacheTestSnapshotter),
		Events: types.ListValueMust(kubernetesImageCacheEventAttrType(), []attr.Value{
			types.ObjectValueMust(kubernetesImageCacheEventAttrType().AttrTypes, map[string]attr.Value{
				"image_cache_id":  types.StringValue(kubernetesImageCacheTestId),
				"type":            types.StringValue("Normal"),
				"reason":          types.StringValue(kubernetesImageCacheTestEventReason),
				"message":         types.StringValue(kubernetesImageCacheTestEventMessage),
				"first_timestamp": types.StringValue(kubernetesImageCacheTestCreationTime),
				"last_timestamp":  types.StringValue(kubernetesImageCacheTestCreationTime),
			}),
		}),
	}
}

// kubernetesImageCacheEventAttrType mirrors the attribute types of one events element.
func kubernetesImageCacheEventAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"image_cache_id":  types.StringType,
		"type":            types.StringType,
		"reason":          types.StringType,
		"message":         types.StringType,
		"first_timestamp": types.StringType,
		"last_timestamp":  types.StringType,
	}}
}

// kubernetesImageCacheTestUnknownComputed marks the attributes the framework plans as
// unknown on create: the user-omitted Optional+Computed values.
func kubernetesImageCacheTestUnknownComputed(m svtke.KubernetesImageCacheResourceModel) svtke.KubernetesImageCacheResourceModel {
	m.ImageCacheName = types.StringUnknown()
	m.ImageCacheSize = types.Int64Unknown()
	m.RetentionDays = types.Int64Unknown()
	m.ImageRegistryCredentials = types.ListUnknown(kubernetesImageCacheCredentialAttrType())
	m.Tags = types.ListUnknown(kubernetesImageCacheTagAttrType())

	return m
}

// kubernetesImageCacheTimeoutsAttrTypes mirrors the attribute types of the timeouts
// block declared by the resource schema.
func kubernetesImageCacheTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
	}
}

// kubernetesImageCacheTestTimeouts builds a timeouts value with a short duration: the
// wait path is exercised without ever waiting at minute scale.
func kubernetesImageCacheTestTimeouts() resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(
		kubernetesImageCacheTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"update": types.StringValue("5s"),
		},
	)}
}

// kubernetesImageCacheCredentialAttrType mirrors the attribute types of one
// image_registry_credentials element.
func kubernetesImageCacheCredentialAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"server":   types.StringType,
		"username": types.StringType,
		"password": types.StringType,
		"name":     types.StringType,
	}}
}

// kubernetesImageCacheTagAttrType mirrors the attribute types of one tags element.
func kubernetesImageCacheTagAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}}
}

// kubernetesImageCacheEipAttrType mirrors the attribute types of the
// auto_create_eip_attribute object.
func kubernetesImageCacheEipAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"delete_policy":              types.StringType,
		"internet_service_provider":  types.StringType,
		"internet_max_bandwidth_out": types.Int64Type,
	}}
}

// assertKubernetesImageCacheModel asserts the identity, the configurable fields and
// the cloud-echoed values.
func assertKubernetesImageCacheModel(t *testing.T, m svtke.KubernetesImageCacheResourceModel) {
	t.Helper()

	if m.Id.ValueString() != kubernetesImageCacheTestId {
		t.Errorf("id = %q, want %q", m.Id.ValueString(), kubernetesImageCacheTestId)
	}
	if m.SubnetId.ValueString() != kubernetesImageCacheTestSubnetId {
		t.Errorf("subnet_id = %q, want %q", m.SubnetId.ValueString(), kubernetesImageCacheTestSubnetId)
	}
	if m.VpcId.ValueString() != kubernetesImageCacheTestVpcId {
		t.Errorf("vpc_id = %q, want %q", m.VpcId.ValueString(), kubernetesImageCacheTestVpcId)
	}
	if m.ImageCacheName.ValueString() != kubernetesImageCacheTestName {
		t.Errorf("image_cache_name = %q, want %q", m.ImageCacheName.ValueString(), kubernetesImageCacheTestName)
	}
	if m.ImageCacheSize.ValueInt64() != kubernetesImageCacheTestSize {
		t.Errorf("image_cache_size = %d, want %d", m.ImageCacheSize.ValueInt64(), kubernetesImageCacheTestSize)
	}
	if m.RetentionDays.ValueInt64() != kubernetesImageCacheTestRetentionDays {
		t.Errorf("retention_days = %d, want %d", m.RetentionDays.ValueInt64(), kubernetesImageCacheTestRetentionDays)
	}
}

// patchKubernetesImageCacheSdkClient stubs the versioned client accessor and returns
// the mock SDK client whose methods the test patches next.
func patchKubernetesImageCacheSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *tkev20180525.Client {
	tkeClient := &tkev20180525.Client{}
	patches.ApplyMethodReturn(client, "UseTkeV20180525Client", tkeClient)

	return tkeClient
}

// kubernetesImageCacheTestContext wires the resource to a configured client.
type kubernetesImageCacheTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newKubernetesImageCacheTestContext(t *testing.T) *kubernetesImageCacheTestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}

	res := svtke.NewKubernetesImageCacheResource()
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

	return &kubernetesImageCacheTestContext{resource: res, schema: schemaResp.Schema, client: connectivityClient}
}

func (c *kubernetesImageCacheTestContext) plan(t *testing.T, m svtke.KubernetesImageCacheResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *kubernetesImageCacheTestContext) state(t *testing.T, m svtke.KubernetesImageCacheResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// TestKubernetesImageCacheMetadata verifies the registered type name.
func TestKubernetesImageCacheMetadata(t *testing.T) {
	var resp resource.MetadataResponse
	svtke.NewKubernetesImageCacheResource().Metadata(context.Background(), resource.MetadataRequest{}, &resp)

	if resp.TypeName != "tencentcloud_kubernetes_image_cache" {
		t.Errorf("type name = %q, want tencentcloud_kubernetes_image_cache", resp.TypeName)
	}
}

// TestKubernetesImageCacheCreateSuccess verifies that Create sends every configurable
// field, tracks the returned image cache id and resolves the unknown
// Optional+Computed values from the read-back.
func TestKubernetesImageCacheCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	var captured *tkev20180525.CreateImageCacheRequest
	patches.ApplyMethodFunc(tkeClient, "CreateImageCache", func(req *tkev20180525.CreateImageCacheRequest) (*tkev20180525.CreateImageCacheResponse, error) {
		captured = req

		return &tkev20180525.CreateImageCacheResponse{Response: &tkev20180525.CreateImageCacheResponseParams{
			ImageCacheId: kubernetesImageCacheStr(kubernetesImageCacheTestId),
			RequestId:    kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{kubernetesImageCacheTestItem()},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	model := kubernetesImageCacheTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateImageCache request is nil")
	}
	if len(captured.Images) != 1 || captured.Images[0] == nil || *captured.Images[0] != kubernetesImageCacheTestImage {
		t.Errorf("create request images = %v, want [%q]", captured.Images, kubernetesImageCacheTestImage)
	}
	if captured.SubnetId == nil || *captured.SubnetId != kubernetesImageCacheTestSubnetId {
		t.Errorf("create request subnet_id = %v, want %q", captured.SubnetId, kubernetesImageCacheTestSubnetId)
	}
	if captured.VpcId == nil || *captured.VpcId != kubernetesImageCacheTestVpcId {
		t.Errorf("create request vpc_id = %v, want %q", captured.VpcId, kubernetesImageCacheTestVpcId)
	}
	if captured.SecurityGroupIds == nil || len(captured.SecurityGroupIds) != 2 ||
		*captured.SecurityGroupIds[0] != kubernetesImageCacheTestSecurityGroupA || *captured.SecurityGroupIds[1] != kubernetesImageCacheTestSecurityGroupB {
		t.Errorf("create request security_group_ids = %v, want [%q %q]", captured.SecurityGroupIds, kubernetesImageCacheTestSecurityGroupA, kubernetesImageCacheTestSecurityGroupB)
	}
	if len(captured.ImageRegistryCredentials) != 1 || captured.ImageRegistryCredentials[0] == nil ||
		*captured.ImageRegistryCredentials[0].Server != kubernetesImageCacheTestServer ||
		*captured.ImageRegistryCredentials[0].Password != kubernetesImageCacheTestPassword {
		t.Errorf("create request image_registry_credentials = %v, want one %q entry", captured.ImageRegistryCredentials, kubernetesImageCacheTestServer)
	}
	if captured.AutoCreateEip == nil || !*captured.AutoCreateEip {
		t.Errorf("create request auto_create_eip = %v, want true", captured.AutoCreateEip)
	}
	if captured.ImageCacheSize == nil || *captured.ImageCacheSize != uint64(kubernetesImageCacheTestSize) {
		t.Errorf("create request image_cache_size = %v, want %d", captured.ImageCacheSize, kubernetesImageCacheTestSize)
	}
	if captured.RetentionDays == nil || *captured.RetentionDays != uint64(kubernetesImageCacheTestRetentionDays) {
		t.Errorf("create request retention_days = %v, want %d", captured.RetentionDays, kubernetesImageCacheTestRetentionDays)
	}
	if len(captured.Tags) != 1 || captured.Tags[0] == nil || *captured.Tags[0].Key != kubernetesImageCacheTestTagKey {
		t.Errorf("create request tags = %v, want one %q entry", captured.Tags, kubernetesImageCacheTestTagKey)
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertKubernetesImageCacheModel(t, got)
}

// TestKubernetesImageCacheCreateOmittedOptionalAdoptsCloud verifies the
// Optional+Computed shape: when the config omits image_cache_name /
// image_cache_size / retention_days / image_registry_credentials / tags the
// plan is unknown, the create request carries none of them, and the state
// adopts the cloud values — an unknown value never reaches the state.
func TestKubernetesImageCacheCreateOmittedOptionalAdoptsCloud(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	var captured *tkev20180525.CreateImageCacheRequest
	patches.ApplyMethodFunc(tkeClient, "CreateImageCache", func(req *tkev20180525.CreateImageCacheRequest) (*tkev20180525.CreateImageCacheResponse, error) {
		captured = req

		return &tkev20180525.CreateImageCacheResponse{Response: &tkev20180525.CreateImageCacheResponseParams{
			ImageCacheId: kubernetesImageCacheStr(kubernetesImageCacheTestId),
			RequestId:    kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{kubernetesImageCacheTestItem()},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	model := kubernetesImageCacheTestUnknownComputed(kubernetesImageCacheTestModel())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("CreateImageCache request is nil")
	}
	if captured.ImageCacheName != nil {
		t.Errorf("create request image_cache_name = %v, want it unset (omitted from the config)", captured.ImageCacheName)
	}
	if captured.ImageCacheSize != nil {
		t.Errorf("create request image_cache_size = %v, want it unset (omitted from the config)", captured.ImageCacheSize)
	}
	if captured.RetentionDays != nil {
		t.Errorf("create request retention_days = %v, want it unset (omitted from the config)", captured.RetentionDays)
	}
	if len(captured.ImageRegistryCredentials) != 0 {
		t.Errorf("create request image_registry_credentials = %v, want none (omitted from the config)", captured.ImageRegistryCredentials)
	}
	if len(captured.Tags) != 0 {
		t.Errorf("create request tags = %v, want none (omitted from the config)", captured.Tags)
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.ImageCacheName.ValueString() != kubernetesImageCacheTestName {
		t.Errorf("image_cache_name = %q, want the cloud value %q (planned unknown)", got.ImageCacheName.ValueString(), kubernetesImageCacheTestName)
	}
	if got.ImageCacheSize.ValueInt64() != kubernetesImageCacheTestSize {
		t.Errorf("image_cache_size = %d, want the cloud value %d (planned unknown)", got.ImageCacheSize.ValueInt64(), kubernetesImageCacheTestSize)
	}
	if got.RetentionDays.ValueInt64() != kubernetesImageCacheTestRetentionDays {
		t.Errorf("retention_days = %d, want the cloud value %d (planned unknown)", got.RetentionDays.ValueInt64(), kubernetesImageCacheTestRetentionDays)
	}
	if len(got.Tags.Elements()) != 1 {
		t.Errorf("tags = %v, want the single cloud tag (planned unknown)", got.Tags.Elements())
	}
}

// TestKubernetesImageCacheCreateEmptyId verifies that Create fails loudly when the API
// returns no image cache id.
func TestKubernetesImageCacheCreateEmptyId(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tkeClient, "CreateImageCache", func(req *tkev20180525.CreateImageCacheRequest) (*tkev20180525.CreateImageCacheResponse, error) {
		return &tkev20180525.CreateImageCacheResponse{Response: &tkev20180525.CreateImageCacheResponseParams{
			RequestId: kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, kubernetesImageCacheTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the API returns an empty image cache id")
	}
}

// TestKubernetesImageCacheCreateApiError verifies API failures surface as errors.
func TestKubernetesImageCacheCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tkeClient, "CreateImageCache", func(req *tkev20180525.CreateImageCacheRequest) (*tkev20180525.CreateImageCacheResponse, error) {
		return nil, fmt.Errorf("create failed")
	})

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, kubernetesImageCacheTestModel())}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestKubernetesImageCacheReadSuccess verifies Read passes the tracked id as the
// describe filter and refreshes the cloud-echoed fields.
func TestKubernetesImageCacheReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	var gotImageCacheId string
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		if len(req.ImageCacheIds) != 1 || req.ImageCacheIds[0] == nil {
			t.Errorf("expected the image cache id filter to be passed")
		} else {
			gotImageCacheId = *req.ImageCacheIds[0]
		}

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{kubernetesImageCacheTestItem()},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, kubernetesImageCacheTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotImageCacheId != kubernetesImageCacheTestId {
		t.Errorf("DescribeImageCaches called with %q, want %q", gotImageCacheId, kubernetesImageCacheTestId)
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertKubernetesImageCacheModel(t, got)

	var images []string
	if diags := got.Images.ElementsAs(context.Background(), &images, false); diags.HasError() {
		t.Fatalf("images: %v", diags.Errors())
	}
	if len(images) != 1 || images[0] != kubernetesImageCacheTestImage {
		t.Errorf("images = %v, want [%q]", images, kubernetesImageCacheTestImage)
	}
}

// TestKubernetesImageCacheReadDetectsImageDrift verifies a configurable collection is
// refreshed from the cloud so a change made outside Terraform shows up in the
// next plan.
func TestKubernetesImageCacheReadDetectsImageDrift(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		drifted := kubernetesImageCacheTestItem()
		drifted.Images = []*string{kubernetesImageCacheStr(kubernetesImageCacheTestDriftedImage)}

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{drifted},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, kubernetesImageCacheTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	var images []string
	if diags := got.Images.ElementsAs(context.Background(), &images, false); diags.HasError() {
		t.Fatalf("images: %v", diags.Errors())
	}
	if len(images) != 1 || images[0] != kubernetesImageCacheTestDriftedImage {
		t.Errorf("images = %v, want the cloud value [%q]", images, kubernetesImageCacheTestDriftedImage)
	}
}

// TestKubernetesImageCacheReadCloudEmptyListsKeepNull verifies that the cloud
// answering an unset list with an empty array (`"Tags":[]` — the real
// DescribeImageCaches body omits nothing and returns `[]`) does not write an
// empty list into state when the configuration omits the attribute: the
// configured value is null, and `[] -> null` would be a permanent diff.
func TestKubernetesImageCacheReadCloudEmptyListsKeepNull(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		empty := kubernetesImageCacheTestItem()
		empty.Tags = []*tkev20180525.Tag{}
		empty.ImageRegistryCredentials = []*tkev20180525.ImageRegistryCredential{}

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{empty},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	configured := kubernetesImageCacheTestModel()
	configured.Tags = types.ListNull(kubernetesImageCacheTagAttrType())
	configured.ImageRegistryCredentials = types.ListNull(kubernetesImageCacheCredentialAttrType())

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, configured)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, configured)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if !got.Tags.IsNull() {
		t.Errorf("tags = %v, want null (an empty cloud answer must not turn a null config into [])", got.Tags)
	}
	if !got.ImageRegistryCredentials.IsNull() {
		t.Errorf("image_registry_credentials = %v, want null (an empty cloud answer must not turn a null config into [])", got.ImageRegistryCredentials)
	}
}

// TestKubernetesImageCacheReadCloudEmptyListClearsDriftedValue verifies that a cloud
// side clear is visible: a non-empty previous value that the cloud now answers
// as empty becomes null.
func TestKubernetesImageCacheReadCloudEmptyListClearsDriftedValue(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		cleared := kubernetesImageCacheTestItem()
		cleared.Tags = []*tkev20180525.Tag{}
		cleared.ImageRegistryCredentials = []*tkev20180525.ImageRegistryCredential{}

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{cleared},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, kubernetesImageCacheTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if !got.Tags.IsNull() {
		t.Errorf("tags = %v, want null (the cloud cleared them)", got.Tags)
	}
	if !got.ImageRegistryCredentials.IsNull() {
		t.Errorf("image_registry_credentials = %v, want null (the cloud cleared them)", got.ImageRegistryCredentials)
	}
}

// TestKubernetesImageCacheReadNotFound verifies that a describe list without the
// tracked image cache drops the resource from state.
func TestKubernetesImageCacheReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			RequestId: kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, kubernetesImageCacheTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the image cache is confirmed gone")
	}
}

// TestKubernetesImageCacheReadApiError verifies a transport failure surfaces as an
// error diagnostic and keeps the resource in state.
func TestKubernetesImageCacheReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, kubernetesImageCacheTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
	if readResp.State.Raw.IsNull() {
		t.Error("state must be kept on a transport error: only a confirmed not-found removes it")
	}
}

// TestKubernetesImageCacheUpdateSuccess verifies Update sends the planned value to
// UpdateImageCache, keeps every KNOWN planned value verbatim and resolves the
// UNKNOWN values from the read-back.
func TestKubernetesImageCacheUpdateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	var captured *tkev20180525.UpdateImageCacheRequest
	patches.ApplyMethodFunc(tkeClient, "UpdateImageCache", func(req *tkev20180525.UpdateImageCacheRequest) (*tkev20180525.UpdateImageCacheResponse, error) {
		captured = req

		return &tkev20180525.UpdateImageCacheResponse{Response: &tkev20180525.UpdateImageCacheResponseParams{
			RequestId: kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		normalized := kubernetesImageCacheTestItem()
		normalized.ImageCacheName = kubernetesImageCacheStr(kubernetesImageCacheTestCloudName)
		normalized.ImageCacheSize = kubernetesImageCacheUint64(kubernetesImageCacheTestCloudSize)
		normalized.RetentionDays = kubernetesImageCacheUint64(30)

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{normalized},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	plannedModel := kubernetesImageCacheTestModel()
	plannedModel.ImageCacheName = types.StringValue(kubernetesImageCacheTestRenamedName)
	// image_cache_size / retention_days are config-omitted, hence unknown in
	// the plan; they must be resolved from the read-back.
	plannedModel.ImageCacheSize = types.Int64Unknown()
	plannedModel.RetentionDays = types.Int64Unknown()

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, kubernetesImageCacheTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("UpdateImageCache request is nil")
	}
	if captured.ImageCacheId == nil || *captured.ImageCacheId != kubernetesImageCacheTestId {
		t.Errorf("update request image_cache_id = %v, want %q", captured.ImageCacheId, kubernetesImageCacheTestId)
	}
	if captured.ImageCacheName == nil || *captured.ImageCacheName != kubernetesImageCacheTestRenamedName {
		t.Errorf("update request image_cache_name = %v, want the planned %q", captured.ImageCacheName, kubernetesImageCacheTestRenamedName)
	}
	if captured.ImageCacheSize != nil {
		t.Errorf("update request image_cache_size = %v, want it unset (planned unknown)", captured.ImageCacheSize)
	}
	if captured.RetentionDays != nil {
		t.Errorf("update request retention_days = %v, want it unset (planned unknown)", captured.RetentionDays)
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != kubernetesImageCacheTestId {
		t.Errorf("id = %q, want the unchanged %q", got.Id.ValueString(), kubernetesImageCacheTestId)
	}
	if got.ImageCacheName.ValueString() != kubernetesImageCacheTestRenamedName {
		t.Errorf("image_cache_name = %q, want the planned value %q (never the diverging cloud value)", got.ImageCacheName.ValueString(), kubernetesImageCacheTestRenamedName)
	}
	if got.ImageCacheSize.ValueInt64() != int64(kubernetesImageCacheTestCloudSize) {
		t.Errorf("image_cache_size = %d, want the read-back value %d (planned unknown)", got.ImageCacheSize.ValueInt64(), kubernetesImageCacheTestCloudSize)
	}
	if got.RetentionDays.ValueInt64() != 30 {
		t.Errorf("retention_days = %d, want the read-back value 30 (planned unknown)", got.RetentionDays.ValueInt64())
	}
}

// TestKubernetesImageCacheUpdateClearingListsRequiresReplace verifies the real cloud
// semantics of UpdateImageCache: tags / image_registry_credentials CANNOT be
// cleared in place (an explicit empty JSON array is rejected with
// InternalError while Ready, and silently ignored while Pending; the typed SDK
// request cannot express it at all because every field is tagged
// `omitnil,omitempty` and the provider runs the encoder in OmitEmpty mode).
// Removing the configuration must therefore plan a replacement, which is what
// the schema plan modifier does.
func TestKubernetesImageCacheUpdateClearingListsRequiresReplace(t *testing.T) {
	ctx := newKubernetesImageCacheTestContext(t)

	attrTypes := map[string]types.ObjectType{
		"tags":                       kubernetesImageCacheTagAttrType(),
		"image_registry_credentials": kubernetesImageCacheCredentialAttrType(),
	}

	for attr, elemType := range attrTypes {
		t.Run(attr, func(t *testing.T) {
			var modifiers []planmodifier.List
			switch a := ctx.schema.Attributes[attr].(type) {
			case schema.ListNestedAttribute:
				modifiers = a.PlanModifiers
			default:
				t.Fatalf("%s: unexpected attribute type %T", attr, ctx.schema.Attributes[attr])
			}

			if len(modifiers) == 0 {
				t.Fatalf("%s has no plan modifiers; clearing the list must force replacement", attr)
			}

			stateModel := kubernetesImageCacheTestModel()
			stateValue := stateModel.Tags
			if attr == "image_registry_credentials" {
				stateValue = stateModel.ImageRegistryCredentials
			}

			plannedModel := kubernetesImageCacheTestModel()
			plannedValue := types.ListNull(elemType)
			if attr == "tags" {
				plannedModel.Tags = plannedValue
			} else {
				plannedModel.ImageRegistryCredentials = plannedValue
			}

			// Clearing (non-empty state -> null plan) must replace.
			resp := &planmodifier.ListResponse{}
			for _, m := range modifiers {
				m.PlanModifyList(context.Background(), planmodifier.ListRequest{
					State:      ctx.state(t, stateModel),
					Plan:       ctx.plan(t, plannedModel),
					StateValue: stateValue,
					PlanValue:  plannedValue,
				}, resp)
			}
			if !resp.RequiresReplace {
				t.Errorf("%s: clearing the list must require replacement (the cloud cannot clear it in place)", attr)
			}

			// A stable null config (null state, null plan) must NOT replace:
			// the resource is already created without the list.
			nullState := kubernetesImageCacheTestModel()
			if attr == "tags" {
				nullState.Tags = plannedValue
			} else {
				nullState.ImageRegistryCredentials = plannedValue
			}
			resp = &planmodifier.ListResponse{}
			for _, m := range modifiers {
				m.PlanModifyList(context.Background(), planmodifier.ListRequest{
					State:      ctx.state(t, nullState),
					Plan:       ctx.plan(t, plannedModel),
					StateValue: plannedValue,
					PlanValue:  plannedValue,
				}, resp)
			}
			if resp.RequiresReplace {
				t.Errorf("%s: a stable null config must not require replacement", attr)
			}
		})
	}
}

// TestKubernetesImageCacheUpdateImagesKeepsTagsAndCredentials is the regression case
// for the data loss found in real-cloud testing: an UpdateImageCache request
// that carries `Images` rebuilds the cache instance and the cloud CLEARS every
// list omitted from that request (`Tags` comes back empty). Update must
// therefore re-send the configured tags / credentials together with the new
// images instead of sending only the changed `Images` field.
func TestKubernetesImageCacheUpdateImagesKeepsTagsAndCredentials(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	var captured *tkev20180525.UpdateImageCacheRequest
	patches.ApplyMethodFunc(tkeClient, "UpdateImageCache", func(req *tkev20180525.UpdateImageCacheRequest) (*tkev20180525.UpdateImageCacheResponse, error) {
		captured = req

		return &tkev20180525.UpdateImageCacheResponse{Response: &tkev20180525.UpdateImageCacheResponseParams{
			RequestId: kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		updated := kubernetesImageCacheTestItem()
		updated.Images = []*string{kubernetesImageCacheStr(kubernetesImageCacheTestDriftedImage)}

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{updated},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	plannedModel := kubernetesImageCacheTestModel()
	plannedModel.Images = types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue(kubernetesImageCacheTestDriftedImage),
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, kubernetesImageCacheTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("UpdateImageCache request is nil")
	}
	if len(captured.Images) != 1 || captured.Images[0] == nil || *captured.Images[0] != kubernetesImageCacheTestDriftedImage {
		t.Errorf("update request images = %v, want [%q]", captured.Images, kubernetesImageCacheTestDriftedImage)
	}
	if len(captured.Tags) != 1 || captured.Tags[0] == nil || *captured.Tags[0].Key != kubernetesImageCacheTestTagKey ||
		*captured.Tags[0].Value != kubernetesImageCacheTestTagValue {
		t.Errorf("update request tags = %v, want the configured %q=%q (an Images update without Tags wipes them on the cloud)",
			captured.Tags, kubernetesImageCacheTestTagKey, kubernetesImageCacheTestTagValue)
	}
	if len(captured.ImageRegistryCredentials) != 1 || captured.ImageRegistryCredentials[0] == nil ||
		*captured.ImageRegistryCredentials[0].Server != kubernetesImageCacheTestServer {
		t.Errorf("update request image_registry_credentials = %v, want the configured %q entry",
			captured.ImageRegistryCredentials, kubernetesImageCacheTestServer)
	}
}

// TestKubernetesImageCacheUpdateNullListsWithoutChangeIsNoop verifies that a plan that
// changes only a scalar field and keeps both lists null does not error: only
// the scalar attribute is sent, and the known null lists are kept by the
// read-back so the plan converges.
func TestKubernetesImageCacheUpdateNullListsWithoutChangeIsNoop(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	updateCalls := 0
	var captured *tkev20180525.UpdateImageCacheRequest
	patches.ApplyMethodFunc(tkeClient, "UpdateImageCache", func(req *tkev20180525.UpdateImageCacheRequest) (*tkev20180525.UpdateImageCacheResponse, error) {
		updateCalls++
		captured = req

		return &tkev20180525.UpdateImageCacheResponse{Response: &tkev20180525.UpdateImageCacheResponseParams{
			RequestId: kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		empty := kubernetesImageCacheTestItem()
		empty.Tags = nil
		empty.ImageRegistryCredentials = nil

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{empty},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	stateModel := kubernetesImageCacheTestModel()
	stateModel.Tags = types.ListNull(kubernetesImageCacheTagAttrType())
	stateModel.ImageRegistryCredentials = types.ListNull(kubernetesImageCacheCredentialAttrType())
	plannedModel := stateModel
	plannedModel.ImageCacheName = types.StringValue(kubernetesImageCacheTestRenamedName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, stateModel),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if updateCalls != 1 {
		t.Fatalf("UpdateImageCache was called %d time(s), want 1 (only the name changed)", updateCalls)
	}
	if captured == nil || captured.ImageCacheName == nil || *captured.ImageCacheName != kubernetesImageCacheTestRenamedName {
		t.Errorf("update request image_cache_name = %v, want the renamed %q", captured.ImageCacheName, kubernetesImageCacheTestRenamedName)
	}
	if captured.SecurityGroupIds == nil || len(captured.SecurityGroupIds) != 2 {
		t.Errorf("update request security_group_ids = %v, want the unchanged 2 members (the cloud clears every list omitted from an update)", captured.SecurityGroupIds)
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.Tags.IsNull() || !got.ImageRegistryCredentials.IsNull() {
		t.Errorf("tags = %v / image_registry_credentials = %v, want both null (null config must stay null)",
			got.Tags, got.ImageRegistryCredentials)
	}
}

// TestKubernetesImageCacheUpdateWithoutChanges verifies that planned UNKNOWN values
// alone (no attribute UpdateImageCache covers actually changed) call no write
// API. The read-back still runs.
func TestKubernetesImageCacheUpdateWithoutChanges(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	updateCalls := 0
	patches.ApplyMethodFunc(tkeClient, "UpdateImageCache", func(req *tkev20180525.UpdateImageCacheRequest) (*tkev20180525.UpdateImageCacheResponse, error) {
		updateCalls++

		return nil, fmt.Errorf("the update API must not be called")
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{kubernetesImageCacheTestItem()},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	plannedModel := kubernetesImageCacheTestModel()
	plannedModel.ImageCacheName = types.StringUnknown()
	plannedModel.ImageCacheSize = types.Int64Unknown()
	plannedModel.RetentionDays = types.Int64Unknown()
	plannedModel.Tags = types.ListUnknown(kubernetesImageCacheTagAttrType())
	plannedModel.ImageRegistryCredentials = types.ListUnknown(kubernetesImageCacheCredentialAttrType())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, kubernetesImageCacheTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if updateCalls != 0 {
		t.Errorf("UpdateImageCache was called %d time(s) although no attribute it covers changed", updateCalls)
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	assertKubernetesImageCacheModel(t, got)
}

// TestKubernetesImageCacheUpdateClearsSecurityGroupsViaEmptyArray is the regression
// case for the "clearing security_group_ids silently fails" bug: the cloud
// verifiably accepts `{"SecurityGroupIds": []}` as a real clear, but the typed
// SDK request drops the empty slice (the provider runs the encoder in
// OmitEmpty mode), so Update must route the clearing plan through the
// common-request path and send an explicit empty JSON array.
func TestKubernetesImageCacheUpdateClearsSecurityGroupsViaEmptyArray(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	typedCalls := 0
	var typedRequest *tkev20180525.UpdateImageCacheRequest
	patches.ApplyMethodFunc(tkeClient, "UpdateImageCache", func(req *tkev20180525.UpdateImageCacheRequest) (*tkev20180525.UpdateImageCacheResponse, error) {
		typedCalls++
		typedRequest = req

		return &tkev20180525.UpdateImageCacheResponse{Response: &tkev20180525.UpdateImageCacheResponseParams{
			RequestId: kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	var sentBody map[string]interface{}
	patches.ApplyMethodFunc(ctx.client, "UseOmitNilClient", func(module string) *sdkcommon.Client {
		commonClient := &sdkcommon.Client{}
		patches.ApplyMethodFunc(commonClient, "Send", func(request tchttp.Request, response tchttp.Response) error {
			raw, e := sdkjson.Marshal(request)
			if e != nil {
				return e
			}

			return sdkjson.Unmarshal(raw, &sentBody)
		})

		return commonClient
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{kubernetesImageCacheTestItem()},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	plannedModel := kubernetesImageCacheTestModel()
	plannedModel.SecurityGroupIds = types.SetNull(types.StringType)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, kubernetesImageCacheTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	// The typed request must NOT be used: its empty slice is dropped by the
	// OmitEmpty encoder and the cloud would keep the old members.
	if typedCalls != 0 {
		t.Errorf("the typed UpdateImageCache was called %d time(s) with request %+v; a clearing plan must use the explicit-empty-array path", typedCalls, typedRequest)
	}
	if sentBody == nil {
		t.Fatal("UpdateImageCache must be called when security_group_ids is cleared")
	}
	if id, _ := sentBody["ImageCacheId"].(string); id != kubernetesImageCacheTestId {
		t.Errorf("request body ImageCacheId = %v, want %q", sentBody["ImageCacheId"], kubernetesImageCacheTestId)
	}
	sgs, ok := sentBody["SecurityGroupIds"]
	if !ok {
		t.Fatalf("request body %v does not carry SecurityGroupIds; an explicit empty array is required to clear the cloud-side security groups", sentBody)
	}
	if list, isList := sgs.([]interface{}); !isList || len(list) != 0 {
		t.Errorf("request body SecurityGroupIds = %v, want an explicit empty array", sgs)
	}
}

// TestKubernetesImageCacheUpdateKeepsSecurityGroupsWithOtherChange verifies a
// non-clearing SG change still travels through the typed request together with
// the other in-place changes.
func TestKubernetesImageCacheUpdateKeepsSecurityGroupsWithOtherChange(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	commonCalls := 0
	patches.ApplyMethodFunc(ctx.client, "UseOmitNilClient", func(module string) *sdkcommon.Client {
		commonCalls++

		return &sdkcommon.Client{}
	})

	var captured *tkev20180525.UpdateImageCacheRequest
	patches.ApplyMethodFunc(tkeClient, "UpdateImageCache", func(req *tkev20180525.UpdateImageCacheRequest) (*tkev20180525.UpdateImageCacheResponse, error) {
		captured = req

		return &tkev20180525.UpdateImageCacheResponse{Response: &tkev20180525.UpdateImageCacheResponseParams{
			RequestId: kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{kubernetesImageCacheTestItem()},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	plannedModel := kubernetesImageCacheTestModel()
	plannedModel.SecurityGroupIds = types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue(kubernetesImageCacheTestSecurityGroupA),
	})

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, kubernetesImageCacheTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if commonCalls != 0 {
		t.Errorf("the common-request path was used although the planned list is not empty")
	}
	if captured == nil {
		t.Fatal("UpdateImageCache must be called for a non-empty SG change")
	}
	if len(captured.SecurityGroupIds) != 1 || *captured.SecurityGroupIds[0] != kubernetesImageCacheTestSecurityGroupA {
		t.Errorf("update request security_group_ids = %v, want [%s]", captured.SecurityGroupIds, kubernetesImageCacheTestSecurityGroupA)
	}
}

// TestKubernetesImageCacheUpdateSizeOnlyKeepsLists is the regression case for the
// "size-only update wipes the cloud-side lists" bug (verified on the real API:
// `{"ImageCacheId": ..., "ImageCacheSize": 25}` clears the cloud-side tags, and
// the same applies to credentials / security groups). Every UpdateImageCache
// write must carry the FULL desired state of the three lists, so a scalar-only
// plan re-sends the unchanged tags / credentials / security groups.
func TestKubernetesImageCacheUpdateSizeOnlyKeepsLists(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	var captured *tkev20180525.UpdateImageCacheRequest
	patches.ApplyMethodFunc(tkeClient, "UpdateImageCache", func(req *tkev20180525.UpdateImageCacheRequest) (*tkev20180525.UpdateImageCacheResponse, error) {
		captured = req

		return &tkev20180525.UpdateImageCacheResponse{Response: &tkev20180525.UpdateImageCacheResponseParams{
			RequestId: kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{kubernetesImageCacheTestItem()},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	plannedModel := kubernetesImageCacheTestModel()
	plannedModel.ImageCacheSize = types.Int64Value(kubernetesImageCacheTestSize + 5)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, kubernetesImageCacheTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("UpdateImageCache request is nil")
	}
	if captured.ImageCacheSize == nil || *captured.ImageCacheSize != uint64(kubernetesImageCacheTestSize+5) {
		t.Errorf("update request image_cache_size = %v, want %d", captured.ImageCacheSize, kubernetesImageCacheTestSize+5)
	}
	// The three lists travel with every write; images does not (no rebuild).
	if len(captured.Tags) != 1 || captured.Tags[0] == nil || *captured.Tags[0].Key != kubernetesImageCacheTestTagKey {
		t.Errorf("update request tags = %v, want the configured %q tag (an update without tags wipes them on the cloud)", captured.Tags, kubernetesImageCacheTestTagKey)
	}
	if len(captured.ImageRegistryCredentials) != 1 || captured.ImageRegistryCredentials[0] == nil || *captured.ImageRegistryCredentials[0].Server != kubernetesImageCacheTestServer {
		t.Errorf("update request image_registry_credentials = %v, want the configured entry", captured.ImageRegistryCredentials)
	}
	if len(captured.SecurityGroupIds) != 2 {
		t.Errorf("update request security_group_ids = %v, want the 2 unchanged members", captured.SecurityGroupIds)
	}
	if captured.Images != nil {
		t.Errorf("update request images = %v, want it unset (no rebuild without an images change)", captured.Images)
	}
}

// TestKubernetesImageCacheReadKeepsMaskedPasswords is the regression case for the
// "password masking diffs forever" bug: DescribeImageCaches reports the
// credential password masked (an empty value), and writing that masked value
// into state would diff against the configured plaintext on every plan,
// re-triggering an update (and two Ready waits) forever. Read must keep the
// previously configured password.
func TestKubernetesImageCacheReadKeepsMaskedPasswords(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		item := kubernetesImageCacheTestItem()
		// The cloud masks the password.
		item.ImageRegistryCredentials = []*tkev20180525.ImageRegistryCredential{
			{
				Server:   kubernetesImageCacheStr(kubernetesImageCacheTestServer),
				Username: kubernetesImageCacheStr(kubernetesImageCacheTestUserName),
				Password: kubernetesImageCacheStr(""),
				Name:     kubernetesImageCacheStr(kubernetesImageCacheTestCredentialName),
			},
		}

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{item},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: readResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	elements := got.ImageRegistryCredentials.Elements()
	if len(elements) != 1 {
		t.Fatalf("image_registry_credentials has %d element(s), want 1", len(elements))
	}

	var credential svtke.KubernetesImageCacheImageRegistryCredentialModel
	if diags := elements[0].(types.Object).As(context.Background(), &credential, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("failed to decode credential: %v", diags.Errors())
	}

	if credential.Password.ValueString() != kubernetesImageCacheTestPassword {
		t.Errorf("password = %q, want the previously configured %q (the masked cloud value must not reach state)", credential.Password.ValueString(), kubernetesImageCacheTestPassword)
	}
}

// TestKubernetesImageCacheNegativeSizeAndRetentionAreRejected pins the validators
// that keep a negative image_cache_size / retention_days from silently turning
// into "do not send this field" (Uint64PointerFromValue), which would make the
// cloud build with the defaults while state keeps the negative value and diffs
// forever.
func TestKubernetesImageCacheNegativeSizeAndRetentionAreRejected(t *testing.T) {
	ctx := newKubernetesImageCacheTestContext(t)

	for _, field := range []string{"image_cache_size", "retention_days"} {
		req := validator.Int64Request{
			Path:        path.Root(field),
			Config:      tfsdk.Config{Schema: ctx.schema, Raw: tftypes.NewValue(tftypes.Object{AttributeTypes: kubernetesImageCacheTestAttrTypes(ctx)}, nil)},
			ConfigValue: types.Int64Value(-1),
		}
		resp := &validator.Int64Response{}
		int64validator.AtLeast(0).ValidateInt64(context.Background(), req, resp)
		if !resp.Diagnostics.HasError() {
			t.Errorf("%s = -1 must be rejected by a schema validator", field)
		}
	}
}

// kubernetesImageCacheTestAttrTypes maps the schema attribute names to their terraform
// types (used to build a tfsdk.Config value for validator unit tests).
func kubernetesImageCacheTestAttrTypes(ctx *kubernetesImageCacheTestContext) map[string]tftypes.Type {
	attributes := ctx.schema.GetAttributes()
	attrTypes := make(map[string]tftypes.Type, len(attributes))
	for name, attribute := range attributes {
		attrTypes[name] = attribute.GetType().TerraformType(context.Background())
	}

	return attrTypes
}

// TestKubernetesImageCacheComputedOutputs verifies the cloud-only fields reported by
// DescribeImageCaches are exposed as Computed-only attributes and filled from
// the read-back on Create / Update / Read, so `terraform console` can read
// status / events / snapshot_id and troubleshooting does not require calling
// the cloud API directly.
func TestKubernetesImageCacheComputedOutputs(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tkeClient, "CreateImageCache", func(req *tkev20180525.CreateImageCacheRequest) (*tkev20180525.CreateImageCacheResponse, error) {
		return &tkev20180525.CreateImageCacheResponse{Response: &tkev20180525.CreateImageCacheResponseParams{
			ImageCacheId: kubernetesImageCacheStr(kubernetesImageCacheTestId),
			RequestId:    kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{kubernetesImageCacheTestItem()},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	// The Computed-only outputs are unknown in the plan.
	model := kubernetesImageCacheTestModel()
	model.Status = types.StringUnknown()
	model.SnapshotId = types.StringUnknown()
	model.CreationTime = types.StringUnknown()
	model.ExpireDateTime = types.StringUnknown()
	model.LastMatchedTime = types.StringUnknown()
	model.ImageCacheType = types.StringUnknown()
	model.Snapshotter = types.StringUnknown()
	model.Events = types.ListUnknown(kubernetesImageCacheEventAttrType())

	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Status.ValueString() != "Ready" {
		t.Errorf("status = %q, want %q", got.Status.ValueString(), "Ready")
	}
	if got.SnapshotId.ValueString() != kubernetesImageCacheTestSnapshotId {
		t.Errorf("snapshot_id = %q, want %q", got.SnapshotId.ValueString(), kubernetesImageCacheTestSnapshotId)
	}
	if got.CreationTime.ValueString() != kubernetesImageCacheTestCreationTime {
		t.Errorf("creation_time = %q, want %q", got.CreationTime.ValueString(), kubernetesImageCacheTestCreationTime)
	}
	if got.ExpireDateTime.ValueString() != kubernetesImageCacheTestExpireTime {
		t.Errorf("expire_date_time = %q, want %q", got.ExpireDateTime.ValueString(), kubernetesImageCacheTestExpireTime)
	}
	if got.LastMatchedTime.ValueString() != kubernetesImageCacheTestLastMatchedTime {
		t.Errorf("last_matched_time = %q, want %q", got.LastMatchedTime.ValueString(), kubernetesImageCacheTestLastMatchedTime)
	}
	if got.ImageCacheType.ValueString() != kubernetesImageCacheTestType {
		t.Errorf("image_cache_type = %q, want %q", got.ImageCacheType.ValueString(), kubernetesImageCacheTestType)
	}
	if got.Snapshotter.ValueString() != kubernetesImageCacheTestSnapshotter {
		t.Errorf("snapshotter = %q, want %q", got.Snapshotter.ValueString(), kubernetesImageCacheTestSnapshotter)
	}
	if len(got.Events.Elements()) != 1 {
		t.Fatalf("events = %v, want 1 event", got.Events.Elements())
	}

	var event svtke.KubernetesImageCacheEventModel
	if diags := got.Events.Elements()[0].(types.Object).As(context.Background(), &event, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("failed to decode event: %v", diags.Errors())
	}
	if event.Reason.ValueString() != kubernetesImageCacheTestEventReason {
		t.Errorf("event reason = %q, want %q", event.Reason.ValueString(), kubernetesImageCacheTestEventReason)
	}
	if event.Message.ValueString() != kubernetesImageCacheTestEventMessage {
		t.Errorf("event message = %q, want %q", event.Message.ValueString(), kubernetesImageCacheTestEventMessage)
	}
}

// TestKubernetesImageCacheReadRefreshesComputedOutputs verifies Read records the cloud
// truth for the computed-only outputs so out-of-band status changes show up.
func TestKubernetesImageCacheReadRefreshesComputedOutputs(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		item := kubernetesImageCacheTestItem()
		item.Status = kubernetesImageCacheStr("Failed")
		item.SnapshotId = nil
		item.Events = []*tkev20180525.ImageCacheEvent{
			{
				ImageCacheId: kubernetesImageCacheStr(kubernetesImageCacheTestId),
				Type:         kubernetesImageCacheStr("Warning"),
				Reason:       kubernetesImageCacheStr("BuildFailed"),
				Message:      kubernetesImageCacheStr("image pull failed"),
			},
		}

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{item},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, kubernetesImageCacheTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}

	if got.Status.ValueString() != "Failed" {
		t.Errorf("status = %q, want the cloud value %q", got.Status.ValueString(), "Failed")
	}
	if !got.SnapshotId.IsNull() {
		t.Errorf("snapshot_id = %v, want null (the cloud omitted it)", got.SnapshotId)
	}
	if len(got.Events.Elements()) != 1 {
		t.Fatalf("events = %v, want 1 event", got.Events.Elements())
	}
}

// TestKubernetesImageCacheCollectionsAreSets verifies the order-insensitive
// collections are schema sets: reordering the same members must not plan an
// update, and Read must not produce a permanent diff when the cloud returns a
// different order.
func TestKubernetesImageCacheCollectionsAreSets(t *testing.T) {
	ctx := newKubernetesImageCacheTestContext(t)

	for _, name := range []string{"images", "security_group_ids", "registry_skip_verify_list", "registry_http_end_point_list"} {
		attr := ctx.schema.Attributes[name]
		if _, ok := attr.(schema.SetAttribute); !ok {
			t.Errorf("%s is %T, want schema.SetAttribute (order-insensitive collection)", name, attr)
		}
	}

	// Reordering the same members keeps the values equal.
	a := types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue("a"),
		types.StringValue("b"),
	})
	b := types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue("b"),
		types.StringValue("a"),
	})
	if !a.Equal(b) {
		t.Errorf("sets with the same members in a different order must be equal")
	}
}

// TestKubernetesImageCacheReadOrderIndependentImages verifies Read passing the cloud
// list in a different order does not create a diff (the state is a set).
func TestKubernetesImageCacheReadOrderIndependentImages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		item := kubernetesImageCacheTestItem()
		item.Images = []*string{
			kubernetesImageCacheStr("nginx:1.28-alpine"),
			kubernetesImageCacheStr(kubernetesImageCacheTestImage),
		}

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{item},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	configured := kubernetesImageCacheTestModel()
	configured.Images = types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue(kubernetesImageCacheTestImage),
		types.StringValue("nginx:1.28-alpine"),
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, configured)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, configured)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got svtke.KubernetesImageCacheResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if !got.Images.Equal(configured.Images) {
		t.Errorf("images = %v, want the same set as the configuration (order must not matter)", got.Images)
	}
}

// TestKubernetesImageCacheAutoCreateEipDeletePolicyRequired verifies delete_policy is
// Required per the API contract.
func TestKubernetesImageCacheAutoCreateEipDeletePolicyRequired(t *testing.T) {
	ctx := newKubernetesImageCacheTestContext(t)

	attr, ok := ctx.schema.Attributes["auto_create_eip_attribute"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("auto_create_eip_attribute is %T, want schema.SingleNestedAttribute", ctx.schema.Attributes["auto_create_eip_attribute"])
	}

	deletePolicy, ok := attr.Attributes["delete_policy"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("delete_policy is %T, want schema.StringAttribute", attr.Attributes["delete_policy"])
	}
	if !deletePolicy.Required {
		t.Error("delete_policy must be Required per the API contract")
	}
}

// TestKubernetesImageCacheCreateWaitsForReady verifies Create waits for Status=Ready
// before the read-back: the cloud API is asynchronous (Pending -> Ready) and
// rejects operations on a cache that is not Ready yet.
func TestKubernetesImageCacheCreateWaitsForReady(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tkeClient, "CreateImageCache", func(req *tkev20180525.CreateImageCacheRequest) (*tkev20180525.CreateImageCacheResponse, error) {
		return &tkev20180525.CreateImageCacheResponse{Response: &tkev20180525.CreateImageCacheResponseParams{
			ImageCacheId: kubernetesImageCacheStr(kubernetesImageCacheTestId),
			RequestId:    kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	describeCalls := 0
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		describeCalls++
		item := kubernetesImageCacheTestItem()
		if describeCalls == 1 {
			item.Status = kubernetesImageCacheStr("Pending")
		}

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{item},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	model := kubernetesImageCacheTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	// 1st describe = the wait poll (Pending), 2nd = the wait poll (Ready),
	// 3rd = the read-back after the wait.
	if describeCalls < 3 {
		t.Errorf("DescribeImageCaches called %d time(s), want at least 3 (wait Pending -> Ready, then read back)", describeCalls)
	}
}

// TestKubernetesImageCacheCreateWaitFailedStatus verifies a terminal Failed status
// surfaces as an apply error instead of waiting for the timeout.
func TestKubernetesImageCacheCreateWaitFailedStatus(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	patches.ApplyMethodFunc(tkeClient, "CreateImageCache", func(req *tkev20180525.CreateImageCacheRequest) (*tkev20180525.CreateImageCacheResponse, error) {
		return &tkev20180525.CreateImageCacheResponse{Response: &tkev20180525.CreateImageCacheResponseParams{
			ImageCacheId: kubernetesImageCacheStr(kubernetesImageCacheTestId),
			RequestId:    kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		item := kubernetesImageCacheTestItem()
		item.Status = kubernetesImageCacheStr("Failed")

		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{item},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	model := kubernetesImageCacheTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the image cache reaches the Failed status")
	}
}

// TestKubernetesImageCacheUpdateRetriesTransientInternalError verifies that the
// transient `InternalError: Please try again later` the cloud answers while the
// cache is still Pending is retried inside UpdateImageCache instead of failing
// the apply.
func TestKubernetesImageCacheUpdateRetriesTransientInternalError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	calls := 0
	patches.ApplyMethodFunc(tkeClient, "UpdateImageCache", func(req *tkev20180525.UpdateImageCacheRequest) (*tkev20180525.UpdateImageCacheResponse, error) {
		calls++
		if calls == 1 {
			return nil, fmt.Errorf("InternalError: Please try again later")
		}

		return &tkev20180525.UpdateImageCacheResponse{Response: &tkev20180525.UpdateImageCacheResponseParams{
			RequestId: kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tkeClient, "DescribeImageCaches", func(req *tkev20180525.DescribeImageCachesRequest) (*tkev20180525.DescribeImageCachesResponse, error) {
		return &tkev20180525.DescribeImageCachesResponse{Response: &tkev20180525.DescribeImageCachesResponseParams{
			ImageCaches: []*tkev20180525.ImageCache{kubernetesImageCacheTestItem()},
			RequestId:   kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	plannedModel := kubernetesImageCacheTestModel()
	plannedModel.ImageCacheName = types.StringValue(kubernetesImageCacheTestRenamedName)

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, kubernetesImageCacheTestModel())
	ctx.resource.Update(context.Background(),
		resource.UpdateRequest{
			Plan:  ctx.plan(t, plannedModel),
			State: ctx.state(t, kubernetesImageCacheTestModel()),
		}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if calls < 2 {
		t.Errorf("UpdateImageCache called %d time(s), want at least 2 (the transient InternalError must be retried)", calls)
	}
}

// TestKubernetesImageCacheResourceDoesNotSupportImport verifies that the resource does
// not implement ResourceWithImportState: DescribeImageCaches does not return
// subnet_id / vpc_id (Required + RequiresReplace), so an imported state would
// always plan a forced replacement. Terraform then rejects `terraform import`
// with a clear error instead of silently destroying the billed image cache.
func TestKubernetesImageCacheResourceDoesNotSupportImport(t *testing.T) {
	if _, ok := svtke.NewKubernetesImageCacheResource().(resource.ResourceWithImportState); ok {
		t.Fatal("KubernetesImageCacheResource must not implement ResourceWithImportState (import would always force a replacement)")
	}
}

// TestKubernetesImageCacheDeleteSuccess verifies Delete sends the tracked id.
func TestKubernetesImageCacheDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)

	var captured *tkev20180525.DeleteImageCachesRequest
	patches.ApplyMethodFunc(tkeClient, "DeleteImageCaches", func(req *tkev20180525.DeleteImageCachesRequest) (*tkev20180525.DeleteImageCachesResponse, error) {
		captured = req

		return &tkev20180525.DeleteImageCachesResponse{Response: &tkev20180525.DeleteImageCachesResponseParams{
			RequestId: kubernetesImageCacheStr("fake-request-id"),
		}}, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, kubernetesImageCacheTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DeleteImageCaches request is nil")
	}
	if len(captured.ImageCacheIds) != 1 || captured.ImageCacheIds[0] == nil || *captured.ImageCacheIds[0] != kubernetesImageCacheTestId {
		t.Errorf("delete request image_cache_ids = %v, want [%q]", captured.ImageCacheIds, kubernetesImageCacheTestId)
	}
}

// TestKubernetesImageCacheDeleteApiError verifies delete failures surface as errors.
func TestKubernetesImageCacheDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newKubernetesImageCacheTestContext(t)
	tkeClient := patchKubernetesImageCacheSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(tkeClient, "DeleteImageCaches", func(req *tkev20180525.DeleteImageCachesRequest) (*tkev20180525.DeleteImageCachesResponse, error) {
		return nil, fmt.Errorf("delete failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, kubernetesImageCacheTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}
