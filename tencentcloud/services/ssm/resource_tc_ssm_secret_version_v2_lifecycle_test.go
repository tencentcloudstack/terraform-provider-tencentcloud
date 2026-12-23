package ssm

import (
	"context"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	ssmsdk "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ssm/v20190923"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
)

const (
	ssmSecretVersionV2TestSecretName = "tf-example-secret"
	ssmSecretVersionV2TestVersionId  = "v1"
	ssmSecretVersionV2TestStage      = "Stage_Current"
	ssmSecretVersionV2TestPlain      = "plain-secret-value"
)

func ssmSecretVersionV2TestStr(v string) *string { return &v }

func ssmSecretVersionV2TestUint64(v uint64) *uint64 { return &v }

func ssmSecretVersionV2TestInt64(v int64) *int64 { return &v }

type ssmSecretVersionV2TestContext struct {
	resource *SsmSecretVersionV2Resource
	schema   schema.Schema
	client   *ssmsdk.Client
}

func newSsmSecretVersionV2TestContext(t *testing.T, patches *gomonkey.Patches) *ssmSecretVersionV2TestContext {
	t.Helper()

	connectivityClient := &connectivity.TencentCloudClient{}
	ssmClient := &ssmsdk.Client{}
	patches.ApplyMethodReturn(connectivityClient, "UseSsmClient", ssmClient)

	res := &SsmSecretVersionV2Resource{}
	var configureResp resource.ConfigureResponse
	res.Configure(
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

	return &ssmSecretVersionV2TestContext{resource: res, schema: schemaResp.Schema, client: ssmClient}
}

func (c *ssmSecretVersionV2TestContext) plan(t *testing.T, m SsmSecretVersionV2ResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}
	return plan
}

func (c *ssmSecretVersionV2TestContext) state(t *testing.T, m SsmSecretVersionV2ResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}
	return state
}

func (c *ssmSecretVersionV2TestContext) config(t *testing.T, m SsmSecretVersionV2ResourceModel) tfsdk.Config {
	t.Helper()

	// tfsdk.Config exposes no Set method: build the raw value through a State
	// carrying the same schema and reuse it as the configuration payload.
	state := c.state(t, m)
	return tfsdk.Config{Schema: c.schema, Raw: state.Raw}
}

func ssmSecretVersionV2TestModel(stage types.String) SsmSecretVersionV2ResourceModel {
	return SsmSecretVersionV2ResourceModel{
		Id:             types.StringNull(),
		SecretName:     types.StringValue(ssmSecretVersionV2TestSecretName),
		VersionId:      types.StringValue(ssmSecretVersionV2TestVersionId),
		SecretBinary:   types.StringNull(),
		SecretString:   types.StringValue(ssmSecretVersionV2TestPlain),
		SecretStringWo: types.StringNull(),
		VersionStage:   stage,
	}
}

func ssmSecretVersionV2TestStateModel(stage types.String) SsmSecretVersionV2ResourceModel {
	m := ssmSecretVersionV2TestModel(stage)
	m.Id = types.StringValue(ssmSecretVersionV2TestSecretName + "#" + ssmSecretVersionV2TestVersionId)
	return m
}

func ssmSecretVersionV2TestDescribeSecretResponse(status string) *ssmsdk.DescribeSecretResponse {
	return &ssmsdk.DescribeSecretResponse{
		Response: &ssmsdk.DescribeSecretResponseParams{
			SecretName:       ssmSecretVersionV2TestStr(ssmSecretVersionV2TestSecretName),
			Description:      ssmSecretVersionV2TestStr("desc."),
			KmsKeyId:         ssmSecretVersionV2TestStr(""),
			CreateUin:        ssmSecretVersionV2TestUint64(1250000000),
			Status:           ssmSecretVersionV2TestStr(status),
			DeleteTime:       ssmSecretVersionV2TestUint64(0),
			CreateTime:       ssmSecretVersionV2TestUint64(1700000000),
			SecretType:       ssmSecretVersionV2TestInt64(0),
			AdditionalConfig: ssmSecretVersionV2TestStr(""),
			RequestId:        ssmSecretVersionV2TestStr("fake-request-id"),
		},
	}
}

func ssmSecretVersionV2TestVersionIdsResponse(versionIds ...string) *ssmsdk.ListSecretVersionIdsResponse {
	versions := make([]*ssmsdk.VersionInfo, 0, len(versionIds))
	for _, id := range versionIds {
		versions = append(versions, &ssmsdk.VersionInfo{VersionId: ssmSecretVersionV2TestStr(id)})
	}
	return &ssmsdk.ListSecretVersionIdsResponse{
		Response: &ssmsdk.ListSecretVersionIdsResponseParams{
			SecretName: ssmSecretVersionV2TestStr(ssmSecretVersionV2TestSecretName),
			Versions:   versions,
			RequestId:  ssmSecretVersionV2TestStr("fake-request-id"),
		},
	}
}

func ssmSecretVersionV2TestSecretValueResponse(binary, text string) *ssmsdk.GetSecretValueResponse {
	return &ssmsdk.GetSecretValueResponse{
		Response: &ssmsdk.GetSecretValueResponseParams{
			SecretName:   ssmSecretVersionV2TestStr(ssmSecretVersionV2TestSecretName),
			VersionId:    ssmSecretVersionV2TestStr(ssmSecretVersionV2TestVersionId),
			SecretBinary: ssmSecretVersionV2TestStr(binary),
			SecretString: ssmSecretVersionV2TestStr(text),
			RequestId:    ssmSecretVersionV2TestStr("fake-request-id"),
		},
	}
}

// TestSsmSecretVersionV2Resource_CreateWithVersionStage verifies that Create
// forwards version_stage to PutSecretValue and persists it in state.
func TestSsmSecretVersionV2Resource_CreateWithVersionStage(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newSsmSecretVersionV2TestContext(t, patches)

	var captured *ssmsdk.PutSecretValueRequest
	patches.ApplyMethodFunc(ctx.client, "PutSecretValue", func(req *ssmsdk.PutSecretValueRequest) (*ssmsdk.PutSecretValueResponse, error) {
		captured = req
		return &ssmsdk.PutSecretValueResponse{
			Response: &ssmsdk.PutSecretValueResponseParams{
				SecretName: ssmSecretVersionV2TestStr(ssmSecretVersionV2TestSecretName),
				VersionId:  ssmSecretVersionV2TestStr(ssmSecretVersionV2TestVersionId),
				RequestId:  ssmSecretVersionV2TestStr("fake-request-id"),
			},
		}, nil
	})

	model := ssmSecretVersionV2TestModel(types.StringValue(ssmSecretVersionV2TestStage))
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("PutSecretValue request is nil")
	}
	if captured.VersionStage == nil || *captured.VersionStage != ssmSecretVersionV2TestStage {
		t.Errorf("PutSecretValue VersionStage = %v, want %q", captured.VersionStage, ssmSecretVersionV2TestStage)
	}
	if captured.SecretString == nil || *captured.SecretString != ssmSecretVersionV2TestPlain {
		t.Errorf("PutSecretValue SecretString = %v, want %q", captured.SecretString, ssmSecretVersionV2TestPlain)
	}

	var got SsmSecretVersionV2ResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != ssmSecretVersionV2TestSecretName+"#"+ssmSecretVersionV2TestVersionId {
		t.Errorf("id = %q, want %q", got.Id.ValueString(), ssmSecretVersionV2TestSecretName+"#"+ssmSecretVersionV2TestVersionId)
	}
	if got.VersionStage.ValueString() != ssmSecretVersionV2TestStage {
		t.Errorf("version_stage = %q, want %q", got.VersionStage.ValueString(), ssmSecretVersionV2TestStage)
	}
}

// TestSsmSecretVersionV2Resource_CreateWithoutVersionStage verifies that an
// unset version_stage is not sent to PutSecretValue.
func TestSsmSecretVersionV2Resource_CreateWithoutVersionStage(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newSsmSecretVersionV2TestContext(t, patches)

	var captured *ssmsdk.PutSecretValueRequest
	patches.ApplyMethodFunc(ctx.client, "PutSecretValue", func(req *ssmsdk.PutSecretValueRequest) (*ssmsdk.PutSecretValueResponse, error) {
		captured = req
		return &ssmsdk.PutSecretValueResponse{
			Response: &ssmsdk.PutSecretValueResponseParams{
				SecretName: ssmSecretVersionV2TestStr(ssmSecretVersionV2TestSecretName),
				VersionId:  ssmSecretVersionV2TestStr(ssmSecretVersionV2TestVersionId),
				RequestId:  ssmSecretVersionV2TestStr("fake-request-id"),
			},
		}, nil
	})

	model := ssmSecretVersionV2TestModel(types.StringNull())
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{
		Plan:   ctx.plan(t, model),
		Config: ctx.config(t, model),
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("PutSecretValue request is nil")
	}
	if captured.VersionStage != nil {
		t.Errorf("PutSecretValue VersionStage = %v, want nil", *captured.VersionStage)
	}
}

// TestSsmSecretVersionV2Resource_UpdateVersionStageOnly verifies that a
// version_stage-only change calls UpdateSecret with just the version stage and
// does not resend the secret content.
func TestSsmSecretVersionV2Resource_UpdateVersionStageOnly(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newSsmSecretVersionV2TestContext(t, patches)

	patches.ApplyMethodFunc(ctx.client, "DescribeSecret", func(req *ssmsdk.DescribeSecretRequest) (*ssmsdk.DescribeSecretResponse, error) {
		return ssmSecretVersionV2TestDescribeSecretResponse(SSM_STATUS_ENABLED), nil
	})

	var captured *ssmsdk.UpdateSecretRequest
	patches.ApplyMethodFunc(ctx.client, "UpdateSecret", func(req *ssmsdk.UpdateSecretRequest) (*ssmsdk.UpdateSecretResponse, error) {
		captured = req
		return &ssmsdk.UpdateSecretResponse{
			Response: &ssmsdk.UpdateSecretResponseParams{
				SecretName: ssmSecretVersionV2TestStr(ssmSecretVersionV2TestSecretName),
				VersionId:  ssmSecretVersionV2TestStr(ssmSecretVersionV2TestVersionId),
				RequestId:  ssmSecretVersionV2TestStr("fake-request-id"),
			},
		}, nil
	})

	stateModel := ssmSecretVersionV2TestStateModel(types.StringNull())
	planModel := ssmSecretVersionV2TestStateModel(types.StringValue(ssmSecretVersionV2TestStage))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, planModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("UpdateSecret request is nil")
	}
	if captured.VersionStage == nil || *captured.VersionStage != ssmSecretVersionV2TestStage {
		t.Errorf("UpdateSecret VersionStage = %v, want %q", captured.VersionStage, ssmSecretVersionV2TestStage)
	}
	if captured.SecretString != nil {
		t.Errorf("UpdateSecret SecretString = %v, want nil for a stage-only migration", *captured.SecretString)
	}
	if captured.SecretBinary != nil {
		t.Errorf("UpdateSecret SecretBinary = %v, want nil for a stage-only migration", *captured.SecretBinary)
	}

	var got SsmSecretVersionV2ResourceModel
	if diags := updateResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.VersionStage.ValueString() != ssmSecretVersionV2TestStage {
		t.Errorf("version_stage = %q, want %q", got.VersionStage.ValueString(), ssmSecretVersionV2TestStage)
	}
}

// TestSsmSecretVersionV2Resource_UpdateContentWithVersionStage verifies that a
// content change together with version_stage sends both fields to UpdateSecret.
func TestSsmSecretVersionV2Resource_UpdateContentWithVersionStage(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newSsmSecretVersionV2TestContext(t, patches)

	patches.ApplyMethodFunc(ctx.client, "DescribeSecret", func(req *ssmsdk.DescribeSecretRequest) (*ssmsdk.DescribeSecretResponse, error) {
		return ssmSecretVersionV2TestDescribeSecretResponse(SSM_STATUS_ENABLED), nil
	})

	var captured *ssmsdk.UpdateSecretRequest
	patches.ApplyMethodFunc(ctx.client, "UpdateSecret", func(req *ssmsdk.UpdateSecretRequest) (*ssmsdk.UpdateSecretResponse, error) {
		captured = req
		return &ssmsdk.UpdateSecretResponse{
			Response: &ssmsdk.UpdateSecretResponseParams{
				SecretName: ssmSecretVersionV2TestStr(ssmSecretVersionV2TestSecretName),
				VersionId:  ssmSecretVersionV2TestStr(ssmSecretVersionV2TestVersionId),
				RequestId:  ssmSecretVersionV2TestStr("fake-request-id"),
			},
		}, nil
	})

	stateModel := ssmSecretVersionV2TestStateModel(types.StringNull())
	stateModel.SecretString = types.StringValue("old-plain-secret-value")
	planModel := ssmSecretVersionV2TestStateModel(types.StringValue(ssmSecretVersionV2TestStage))

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, planModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("UpdateSecret request is nil")
	}
	if captured.VersionStage == nil || *captured.VersionStage != ssmSecretVersionV2TestStage {
		t.Errorf("UpdateSecret VersionStage = %v, want %q", captured.VersionStage, ssmSecretVersionV2TestStage)
	}
	if captured.SecretString == nil || *captured.SecretString != ssmSecretVersionV2TestPlain {
		t.Errorf("UpdateSecret SecretString = %v, want %q", captured.SecretString, ssmSecretVersionV2TestPlain)
	}
}

// TestSsmSecretVersionV2Resource_UpdateClearedVersionStage verifies that
// removing version_stage from the configuration skips UpdateSecret when the
// content is unchanged (the API has no operation to unset a label).
func TestSsmSecretVersionV2Resource_UpdateClearedVersionStage(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newSsmSecretVersionV2TestContext(t, patches)

	patches.ApplyMethodFunc(ctx.client, "DescribeSecret", func(req *ssmsdk.DescribeSecretRequest) (*ssmsdk.DescribeSecretResponse, error) {
		return ssmSecretVersionV2TestDescribeSecretResponse(SSM_STATUS_ENABLED), nil
	})

	updateCalls := 0
	patches.ApplyMethodFunc(ctx.client, "UpdateSecret", func(req *ssmsdk.UpdateSecretRequest) (*ssmsdk.UpdateSecretResponse, error) {
		updateCalls++
		return &ssmsdk.UpdateSecretResponse{
			Response: &ssmsdk.UpdateSecretResponseParams{
				SecretName: ssmSecretVersionV2TestStr(ssmSecretVersionV2TestSecretName),
				VersionId:  ssmSecretVersionV2TestStr(ssmSecretVersionV2TestVersionId),
				RequestId:  ssmSecretVersionV2TestStr("fake-request-id"),
			},
		}, nil
	})

	stateModel := ssmSecretVersionV2TestStateModel(types.StringValue(ssmSecretVersionV2TestStage))
	planModel := ssmSecretVersionV2TestStateModel(types.StringNull())

	var updateResp resource.UpdateResponse
	updateResp.State = ctx.state(t, stateModel)
	ctx.resource.Update(context.Background(), resource.UpdateRequest{
		Plan:   ctx.plan(t, planModel),
		State:  ctx.state(t, stateModel),
		Config: ctx.config(t, planModel),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics.Errors())
	}
	if updateCalls != 0 {
		t.Errorf("UpdateSecret called %d time(s), want 0 when only clearing version_stage", updateCalls)
	}
}

// TestSsmSecretVersionV2Resource_ReadSuccess verifies Read refreshes the
// version and keeps the version_stage already recorded in state.
func TestSsmSecretVersionV2Resource_ReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newSsmSecretVersionV2TestContext(t, patches)

	patches.ApplyMethodFunc(ctx.client, "DescribeSecret", func(req *ssmsdk.DescribeSecretRequest) (*ssmsdk.DescribeSecretResponse, error) {
		return ssmSecretVersionV2TestDescribeSecretResponse(SSM_STATUS_ENABLED), nil
	})
	patches.ApplyMethodFunc(ctx.client, "ListSecretVersionIds", func(req *ssmsdk.ListSecretVersionIdsRequest) (*ssmsdk.ListSecretVersionIdsResponse, error) {
		return ssmSecretVersionV2TestVersionIdsResponse(ssmSecretVersionV2TestVersionId), nil
	})
	patches.ApplyMethodFunc(ctx.client, "GetSecretValue", func(req *ssmsdk.GetSecretValueRequest) (*ssmsdk.GetSecretValueResponse, error) {
		return ssmSecretVersionV2TestSecretValueResponse("", ssmSecretVersionV2TestPlain), nil
	})

	stateModel := ssmSecretVersionV2TestStateModel(types.StringValue(ssmSecretVersionV2TestStage))

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	var got SsmSecretVersionV2ResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.SecretString.ValueString() != ssmSecretVersionV2TestPlain {
		t.Errorf("secret_string = %q, want %q", got.SecretString.ValueString(), ssmSecretVersionV2TestPlain)
	}
	if got.VersionStage.ValueString() != ssmSecretVersionV2TestStage {
		t.Errorf("version_stage = %q, want %q", got.VersionStage.ValueString(), ssmSecretVersionV2TestStage)
	}
}

// TestSsmSecretVersionV2Resource_ReadEmptyVersions verifies Read removes the
// resource when the version list is empty.
func TestSsmSecretVersionV2Resource_ReadEmptyVersions(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newSsmSecretVersionV2TestContext(t, patches)

	patches.ApplyMethodFunc(ctx.client, "DescribeSecret", func(req *ssmsdk.DescribeSecretRequest) (*ssmsdk.DescribeSecretResponse, error) {
		return ssmSecretVersionV2TestDescribeSecretResponse(SSM_STATUS_ENABLED), nil
	})
	patches.ApplyMethodFunc(ctx.client, "ListSecretVersionIds", func(req *ssmsdk.ListSecretVersionIdsRequest) (*ssmsdk.ListSecretVersionIdsResponse, error) {
		return ssmSecretVersionV2TestVersionIdsResponse(), nil
	})

	stateModel := ssmSecretVersionV2TestStateModel(types.StringValue(ssmSecretVersionV2TestStage))

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, stateModel)
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, stateModel)}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on confirmed not-found: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed when the version list is empty")
	}
}
