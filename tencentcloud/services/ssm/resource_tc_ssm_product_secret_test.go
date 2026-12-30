package ssm_test

import (
	"testing"

	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	svcssm "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/ssm"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	ssmsdk "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ssm/v20190923"
)

// go test -i; go test -test.run TestAccTencentCloudSsmProductSecretResource_basic -v
func TestAccTencentCloudSsmProductSecretResource_basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tcacctest.AccPreCheck(t)
		},
		Providers: tcacctest.AccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccSsmProductSecret,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloud_ssm_product_secret.product_secret", "description", "for ssm product test"),
					resource.TestCheckResourceAttr("tencentcloud_ssm_product_secret.product_secret", "status", "Disabled"),
				),
			},
			{
				Config: testAccSsmProductSecretUpdate,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloud_ssm_product_secret.product_secret", "description", "for ssm product"),
					resource.TestCheckResourceAttr("tencentcloud_ssm_product_secret.product_secret", "status", "Enabled"),
				),
			},
		},
	})
}

const testAccSsmProductSecret = `
data "tencentcloud_kms_keys" "kms" {
  key_state = 1
}

data "tencentcloud_mysql_instance" "mysql" {
  mysql_id = "cdb-fitq5t9h"
}

resource "tencentcloud_ssm_product_secret" "product_secret" {
  secret_name      = "tf-product-ssm-test"
  user_name_prefix = "test"
  product_name     = "Mysql"
  instance_id      = data.tencentcloud_mysql_instance.mysql.instance_list.0.mysql_id
  domains          = ["10.0.0.0"]
  privileges_list {
    privilege_name = "GlobalPrivileges"
    privileges     = ["ALTER ROUTINE"]
  }
  description = "for ssm product test"
  kms_key_id  = data.tencentcloud_kms_keys.kms.key_list.0.key_id
  status      = "Disabled"

  tags = {
    "createdBy" = "terraform"
  }
}
`

const testAccSsmProductSecretUpdate = `
data "tencentcloud_kms_keys" "kms" {
  key_state = 1
}

data "tencentcloud_mysql_instance" "mysql" {
  mysql_id = "cdb-fitq5t9h"
}

resource "tencentcloud_ssm_product_secret" "product_secret" {
  secret_name      = "tf-product-ssm-test"
  user_name_prefix = "test"
  product_name     = "Mysql"
  instance_id      = data.tencentcloud_mysql_instance.mysql.instance_list.0.mysql_id
  domains          = ["10.0.0.0"]
  privileges_list {
    privilege_name = "GlobalPrivileges"
    privileges     = ["ALTER ROUTINE"]
  }
  description = "for ssm product"
  kms_key_id  = data.tencentcloud_kms_keys.kms.key_list.0.key_id
  status      = "Enabled"

  tags = {
    "createdBy" = "terraform"
  }
}
`

type mockMetaSsmProductSecret struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaSsmProductSecret) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaSsmProductSecret{}

func newMockMetaSsmProductSecret() *mockMetaSsmProductSecret {
	return &mockMetaSsmProductSecret{client: &connectivity.TencentCloudClient{}}
}

func TestSsmProductSecretSchema_DeleteMode(t *testing.T) {
	res := svcssm.ResourceTencentCloudSsmProductSecret()
	field, ok := res.Schema["delete_mode"]
	assert.True(t, ok, "delete_mode should exist in schema")
	assert.Equal(t, schema.TypeInt, field.Type)
	assert.True(t, field.Optional, "delete_mode should be optional")
	assert.False(t, field.Required)
	assert.False(t, field.ForceNew)
	assert.NotEmpty(t, field.Description)
}

func TestSsmProductSecret_Delete_WithDeleteMode(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaSsmProductSecret()
	ssmClient := &ssmsdk.Client{}
	patches.ApplyMethodReturn(meta.client, "UseSsmClient", ssmClient)

	patches.ApplyMethodFunc(ssmClient, "DisableSecret", func(request *ssmsdk.DisableSecretRequest) (*ssmsdk.DisableSecretResponse, error) {
		return ssmsdk.NewDisableSecretResponse(), nil
	})

	var capturedRequest *ssmsdk.DeleteSecretRequest
	patches.ApplyMethodFunc(ssmClient, "DeleteSecret", func(request *ssmsdk.DeleteSecretRequest) (*ssmsdk.DeleteSecretResponse, error) {
		capturedRequest = request
		return ssmsdk.NewDeleteSecretResponse(), nil
	})

	res := svcssm.ResourceTencentCloudSsmProductSecret()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"delete_mode": 1,
	})
	d.SetId("tf-product-ssm-test")

	err := res.Delete(d, meta)
	assert.NoError(t, err)
	assert.NotNil(t, capturedRequest)
	assert.Equal(t, "tf-product-ssm-test", *capturedRequest.SecretName)
	assert.NotNil(t, capturedRequest.DeleteMode)
	assert.Equal(t, uint64(1), *capturedRequest.DeleteMode)
}

func TestSsmProductSecret_Delete_WithoutDeleteMode(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaSsmProductSecret()
	ssmClient := &ssmsdk.Client{}
	patches.ApplyMethodReturn(meta.client, "UseSsmClient", ssmClient)

	patches.ApplyMethodFunc(ssmClient, "DisableSecret", func(request *ssmsdk.DisableSecretRequest) (*ssmsdk.DisableSecretResponse, error) {
		return ssmsdk.NewDisableSecretResponse(), nil
	})

	var capturedRequest *ssmsdk.DeleteSecretRequest
	patches.ApplyMethodFunc(ssmClient, "DeleteSecret", func(request *ssmsdk.DeleteSecretRequest) (*ssmsdk.DeleteSecretResponse, error) {
		capturedRequest = request
		return ssmsdk.NewDeleteSecretResponse(), nil
	})

	res := svcssm.ResourceTencentCloudSsmProductSecret()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
	d.SetId("tf-product-ssm-test")

	err := res.Delete(d, meta)
	assert.NoError(t, err)
	assert.NotNil(t, capturedRequest)
	assert.Nil(t, capturedRequest.DeleteMode)
}
