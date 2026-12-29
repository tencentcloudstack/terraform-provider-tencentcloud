package ssm_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	svcssm "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/ssm"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	ssmsdk "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ssm/v20190923"
)

// go test -i; go test -test.run TestAccTencentCloudSsmSecretVersion_basic -v
func TestAccTencentCloudSsmSecretVersion_basic(t *testing.T) {
	t.Parallel()
	resourceV1Name := "tencentcloud_ssm_secret_version.v1"
	resourceV2Name := "tencentcloud_ssm_secret_version.v2"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { tcacctest.AccPreCheck(t) },
		Providers:    tcacctest.AccProviders,
		CheckDestroy: testAccCheckSsmSecretVersionDestroy,
		Steps: []resource.TestStep{
			{
				Config: TestAccTencentCloudSsmSecretVersionBinaryConfig,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSsmSecretVersionExists(resourceV1Name),
					resource.TestCheckResourceAttr(resourceV1Name, "secret_name", "tf-example-secret"),
					resource.TestCheckResourceAttr(resourceV1Name, "version_id", "v1"),
					resource.TestCheckResourceAttr(resourceV1Name, "secret_binary", "MTIzMTIzMTIzMTIzMTIzQQ=="),
				),
			},
			{
				ResourceName:      resourceV1Name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: TestAccTencentCloudSsmSecretVersionStringConfig,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSsmSecretVersionExists(resourceV2Name),
					resource.TestCheckResourceAttr(resourceV2Name, "secret_name", "tf-example-secret"),
					resource.TestCheckResourceAttr(resourceV2Name, "version_id", "v2"),
					resource.TestCheckResourceAttr(resourceV2Name, "secret_string", "this is secret string"),
				),
			},
			{
				ResourceName:      resourceV2Name,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckSsmSecretVersionDestroy(s *terraform.State) error {
	logId := tccommon.GetLogId(tccommon.ContextNil)
	ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)

	ssmService := svcssm.NewSsmService(tcacctest.AccProvider.Meta().(tccommon.ProviderMeta).GetAPIV3Conn())
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "tencentcloud_ssm_secret_version" {
			continue
		}

		items := strings.Split(rs.Primary.ID, tccommon.FILED_SP)
		if len(items) != 2 {
			return fmt.Errorf("invalid ID %s", rs.Primary.ID)
		}

		secretName := items[0]
		versionId := items[1]
		secretVersion, err := ssmService.DescribeSecretVersion(ctx, secretName, versionId)
		if err != nil {
			if sdkErr, ok := err.(*errors.TencentCloudSDKError); ok {
				if sdkErr.Code == "ResourceNotFound" {
					return nil
				}
			}
			return err
		}
		if secretVersion != nil {
			return fmt.Errorf("[CHECK][SSM secret version][Destroy] check: SSM secret version still exists: %s", rs.Primary.ID)
		}
	}
	return nil
}

func testAccCheckSsmSecretVersionExists(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		logId := tccommon.GetLogId(tccommon.ContextNil)
		ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)

		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("[CHECK][SSM secret version][Exists] check: SSM secret version %s is not found", name)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("[CHECK][SSM secret version][Exists] check:SSM secret version id is not set")
		}
		ssmService := svcssm.NewSsmService(tcacctest.AccProvider.Meta().(tccommon.ProviderMeta).GetAPIV3Conn())

		items := strings.Split(rs.Primary.ID, tccommon.FILED_SP)
		if len(items) != 2 {
			return fmt.Errorf("invalid ID %s", rs.Primary.ID)
		}

		secretName := items[0]
		versionId := items[1]
		secretVersion, err := ssmService.DescribeSecretVersion(ctx, secretName, versionId)
		if err != nil {
			return err
		}
		if secretVersion == nil {
			return fmt.Errorf("[CHECK][SSM secret version][Exists] id %s is not exist", rs.Primary.ID)
		}
		return nil
	}
}

const TestAccTencentCloudSsmSecretVersionBinaryConfig = `
resource "tencentcloud_ssm_secret" "example" {
  secret_name             = "tf-example-secret"
  description             = "desc."
  recovery_window_in_days = 0
  is_enabled              = true

  tags = {
    createdBy = "terraform"
  }
}

resource "tencentcloud_ssm_secret_version" "v1" {
  secret_name   = tencentcloud_ssm_secret.example.secret_name
  version_id    = "v1"
  secret_binary = "MTIzMTIzMTIzMTIzMTIzQQ=="
}
`

const TestAccTencentCloudSsmSecretVersionStringConfig = `
resource "tencentcloud_ssm_secret" "example" {
  secret_name             = "tf-example-secret"
  description             = "desc."
  recovery_window_in_days = 0
  is_enabled              = true

  tags = {
    createdBy = "terraform"
  }
}

resource "tencentcloud_ssm_secret_version" "v2" {
  secret_name   = tencentcloud_ssm_secret.example.secret_name
  version_id    = "v2"
  secret_string = "this is secret string"
}
`

type mockMetaSsmSecretVersion struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaSsmSecretVersion) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaSsmSecretVersion{}

func newMockMetaSsmSecretVersion() *mockMetaSsmSecretVersion {
	return &mockMetaSsmSecretVersion{client: &connectivity.TencentCloudClient{}}
}

func ssmSecretVersionStringPtr(v string) *string {
	return &v
}

func ssmSecretVersionUint64Ptr(v uint64) *uint64 {
	return &v
}

func ssmSecretVersionInt64Ptr(v int64) *int64 {
	return &v
}

func ssmSecretVersionDescribeSecretResponse() *ssmsdk.DescribeSecretResponse {
	resp := ssmsdk.NewDescribeSecretResponse()
	resp.Response = &ssmsdk.DescribeSecretResponseParams{
		SecretName:       ssmSecretVersionStringPtr("tf-example-secret"),
		Description:      ssmSecretVersionStringPtr("desc."),
		KmsKeyId:         ssmSecretVersionStringPtr("kms-key-id"),
		SecretType:       ssmSecretVersionInt64Ptr(0),
		AdditionalConfig: ssmSecretVersionStringPtr(""),
		CreateUin:        ssmSecretVersionUint64Ptr(100000000001),
		Status:           ssmSecretVersionStringPtr("Enabled"),
		DeleteTime:       ssmSecretVersionUint64Ptr(0),
		CreateTime:       ssmSecretVersionUint64Ptr(1700000000),
	}
	return resp
}

func ssmSecretVersionListResponse(versions []*ssmsdk.VersionInfo) *ssmsdk.ListSecretVersionIdsResponse {
	resp := ssmsdk.NewListSecretVersionIdsResponse()
	resp.Response = &ssmsdk.ListSecretVersionIdsResponseParams{
		SecretName: ssmSecretVersionStringPtr("tf-example-secret"),
		Versions:   versions,
	}
	return resp
}

func ssmSecretVersionGetSecretValueResponse() *ssmsdk.GetSecretValueResponse {
	resp := ssmsdk.NewGetSecretValueResponse()
	resp.Response = &ssmsdk.GetSecretValueResponseParams{
		SecretName:   ssmSecretVersionStringPtr("tf-example-secret"),
		VersionId:    ssmSecretVersionStringPtr("v1"),
		SecretBinary: ssmSecretVersionStringPtr(""),
		SecretString: ssmSecretVersionStringPtr("this is secret string"),
	}
	return resp
}

func TestSsmSecretVersionSchema_VersionStage(t *testing.T) {
	res := svcssm.ResourceTencentCloudSsmSecretVersion()
	field, ok := res.Schema["version_stage"]
	assert.True(t, ok, "version_stage should exist in schema")
	assert.Equal(t, schema.TypeString, field.Type)
	assert.True(t, field.Optional, "version_stage should be optional")
	assert.True(t, field.Computed, "version_stage should be computed so the cloud value can be read back")
	assert.False(t, field.Required)
	assert.False(t, field.ForceNew)
}

func TestSsmSecretVersion_Create_WithVersionStage(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaSsmSecretVersion()
	ssmClient := &ssmsdk.Client{}
	patches.ApplyMethodReturn(meta.client, "UseSsmClient", ssmClient)

	var capturedRequest *ssmsdk.PutSecretValueRequest
	patches.ApplyMethodFunc(ssmClient, "PutSecretValue", func(request *ssmsdk.PutSecretValueRequest) (*ssmsdk.PutSecretValueResponse, error) {
		capturedRequest = request
		resp := ssmsdk.NewPutSecretValueResponse()
		resp.Response = &ssmsdk.PutSecretValueResponseParams{
			SecretName: ssmSecretVersionStringPtr("tf-example-secret"),
			VersionId:  ssmSecretVersionStringPtr("v1"),
		}
		return resp, nil
	})
	patches.ApplyMethodFunc(ssmClient, "DescribeSecret", func(request *ssmsdk.DescribeSecretRequest) (*ssmsdk.DescribeSecretResponse, error) {
		return ssmSecretVersionDescribeSecretResponse(), nil
	})
	patches.ApplyMethodFunc(ssmClient, "ListSecretVersionIds", func(request *ssmsdk.ListSecretVersionIdsRequest) (*ssmsdk.ListSecretVersionIdsResponse, error) {
		return ssmSecretVersionListResponse([]*ssmsdk.VersionInfo{
			{
				VersionId:     ssmSecretVersionStringPtr("v1"),
				VersionStages: []*string{ssmSecretVersionStringPtr("Stage_Current")},
			},
		}), nil
	})
	patches.ApplyMethodFunc(ssmClient, "GetSecretValue", func(request *ssmsdk.GetSecretValueRequest) (*ssmsdk.GetSecretValueResponse, error) {
		return ssmSecretVersionGetSecretValueResponse(), nil
	})

	res := svcssm.ResourceTencentCloudSsmSecretVersion()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"secret_name":   "tf-example-secret",
		"version_id":    "v1",
		"secret_string": "this is secret string",
		"version_stage": "Stage_Current",
	})

	err := res.Create(d, meta)
	assert.NoError(t, err)
	assert.NotNil(t, capturedRequest)
	assert.Equal(t, "Stage_Current", *capturedRequest.VersionStage)
	assert.Equal(t, strings.Join([]string{"tf-example-secret", "v1"}, tccommon.FILED_SP), d.Id())
	assert.Equal(t, "Stage_Current", d.Get("version_stage"))
}

func TestSsmSecretVersion_Update_WithVersionStage(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaSsmSecretVersion()
	ssmClient := &ssmsdk.Client{}
	patches.ApplyMethodReturn(meta.client, "UseSsmClient", ssmClient)

	var capturedRequest *ssmsdk.UpdateSecretRequest
	patches.ApplyMethodFunc(ssmClient, "UpdateSecret", func(request *ssmsdk.UpdateSecretRequest) (*ssmsdk.UpdateSecretResponse, error) {
		capturedRequest = request
		resp := ssmsdk.NewUpdateSecretResponse()
		resp.Response = &ssmsdk.UpdateSecretResponseParams{
			SecretName: ssmSecretVersionStringPtr("tf-example-secret"),
			VersionId:  ssmSecretVersionStringPtr("v1"),
		}
		return resp, nil
	})
	patches.ApplyMethodFunc(ssmClient, "DescribeSecret", func(request *ssmsdk.DescribeSecretRequest) (*ssmsdk.DescribeSecretResponse, error) {
		return ssmSecretVersionDescribeSecretResponse(), nil
	})
	patches.ApplyMethodFunc(ssmClient, "ListSecretVersionIds", func(request *ssmsdk.ListSecretVersionIdsRequest) (*ssmsdk.ListSecretVersionIdsResponse, error) {
		return ssmSecretVersionListResponse([]*ssmsdk.VersionInfo{
			{
				VersionId:     ssmSecretVersionStringPtr("v1"),
				VersionStages: []*string{ssmSecretVersionStringPtr("Stage_Current")},
			},
		}), nil
	})
	patches.ApplyMethodFunc(ssmClient, "GetSecretValue", func(request *ssmsdk.GetSecretValueRequest) (*ssmsdk.GetSecretValueResponse, error) {
		return ssmSecretVersionGetSecretValueResponse(), nil
	})

	res := svcssm.ResourceTencentCloudSsmSecretVersion()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"secret_name":   "tf-example-secret",
		"version_id":    "v1",
		"secret_string": "this is secret string",
		"version_stage": "Stage_Current",
	})
	d.SetId(strings.Join([]string{"tf-example-secret", "v1"}, tccommon.FILED_SP))

	err := res.Update(d, meta)
	assert.NoError(t, err)
	assert.NotNil(t, capturedRequest)
	assert.Equal(t, "Stage_Current", *capturedRequest.VersionStage)
}

func TestSsmSecretVersion_Read_NilVersionListResponse(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaSsmSecretVersion()
	ssmClient := &ssmsdk.Client{}
	patches.ApplyMethodReturn(meta.client, "UseSsmClient", ssmClient)

	patches.ApplyMethodFunc(ssmClient, "DescribeSecret", func(request *ssmsdk.DescribeSecretRequest) (*ssmsdk.DescribeSecretResponse, error) {
		return ssmSecretVersionDescribeSecretResponse(), nil
	})
	patches.ApplyMethodFunc(ssmClient, "ListSecretVersionIds", func(request *ssmsdk.ListSecretVersionIdsRequest) (*ssmsdk.ListSecretVersionIdsResponse, error) {
		return nil, nil
	})

	res := svcssm.ResourceTencentCloudSsmSecretVersion()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"secret_name":   "tf-example-secret",
		"version_id":    "v1",
		"secret_string": "this is secret string",
	})
	d.SetId(strings.Join([]string{"tf-example-secret", "v1"}, tccommon.FILED_SP))

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "", d.Id())
}

func TestSsmSecretVersion_Read_EmptyVersionStages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaSsmSecretVersion()
	ssmClient := &ssmsdk.Client{}
	patches.ApplyMethodReturn(meta.client, "UseSsmClient", ssmClient)

	patches.ApplyMethodFunc(ssmClient, "DescribeSecret", func(request *ssmsdk.DescribeSecretRequest) (*ssmsdk.DescribeSecretResponse, error) {
		return ssmSecretVersionDescribeSecretResponse(), nil
	})
	patches.ApplyMethodFunc(ssmClient, "ListSecretVersionIds", func(request *ssmsdk.ListSecretVersionIdsRequest) (*ssmsdk.ListSecretVersionIdsResponse, error) {
		return ssmSecretVersionListResponse([]*ssmsdk.VersionInfo{
			{
				VersionId:     ssmSecretVersionStringPtr("v1"),
				VersionStages: []*string{},
			},
		}), nil
	})
	patches.ApplyMethodFunc(ssmClient, "GetSecretValue", func(request *ssmsdk.GetSecretValueRequest) (*ssmsdk.GetSecretValueResponse, error) {
		return ssmSecretVersionGetSecretValueResponse(), nil
	})

	res := svcssm.ResourceTencentCloudSsmSecretVersion()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"secret_name":   "tf-example-secret",
		"version_id":    "v1",
		"secret_string": "this is secret string",
	})
	d.SetId(strings.Join([]string{"tf-example-secret", "v1"}, tccommon.FILED_SP))

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, strings.Join([]string{"tf-example-secret", "v1"}, tccommon.FILED_SP), d.Id())
	assert.Equal(t, "", d.Get("version_stage"))
}
