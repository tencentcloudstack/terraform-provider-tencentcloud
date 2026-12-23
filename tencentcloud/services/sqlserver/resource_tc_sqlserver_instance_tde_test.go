package sqlserver_test

import (
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	sqlserverv20180328 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sqlserver/v20180328"

	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/sqlserver"
)

// go test -i; go test -test.run TestAccTencentCloudNeedFixSqlserverInstanceTDEResource_basic -v
func TestAccTencentCloudNeedFixSqlserverInstanceTDEResource_basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tcacctest.AccPreCheck(t)
		},
		Providers: tcacctest.AccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccSqlserverInstanceTDE,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("tencentcloud_sqlserver_instance_tde.example", "id"),
					resource.TestCheckResourceAttrSet("tencentcloud_sqlserver_instance_tde.example", "instance_id"),
					resource.TestCheckResourceAttrSet("tencentcloud_sqlserver_instance_tde.example", "certificate_attribution"),
					resource.TestCheckResourceAttrSet("tencentcloud_sqlserver_instance_tde.example", "quote_uin"),
				),
			},
			{
				ResourceName:      "tencentcloud_sqlserver_instance_tde.instance_tde",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

const testAccSqlserverInstanceTDE = tcacctest.DefaultVpcSubnets + tcacctest.DefaultSecurityGroupData + `
data "tencentcloud_availability_zones_by_product" "zones" {
  product = "sqlserver"
}

resource "tencentcloud_sqlserver_basic_instance" "example" {
  name                   = "tf-example"
  availability_zone      = data.tencentcloud_availability_zones_by_product.zones.zones.4.name
  charge_type            = "POSTPAID_BY_HOUR"
  vpc_id                 = local.vpc_id
  subnet_id              = local.subnet_id
  project_id             = 0
  memory                 = 4
  storage                = 100
  cpu                    = 2
  machine_type           = "CLOUD_PREMIUM"
  maintenance_week_set   = [1, 2, 3]
  maintenance_start_time = "09:00"
  maintenance_time_span  = 3
  security_groups        = [local.sg_id]

  tags = {
    "test" = "test"
  }
}

resource "tencentcloud_sqlserver_instance_tde" "instance_tde" {
  instance_id             = tencentcloud_sqlserver_basic_instance.example.id
  certificate_attribution = "self"
}
`

type mockMetaForSqlserverTde struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaForSqlserverTde) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaForSqlserverTde{}

func newMockMetaForSqlserverTde() *mockMetaForSqlserverTde {
	return &mockMetaForSqlserverTde{client: &connectivity.TencentCloudClient{}}
}

func ptrStrSqlserverTde(s string) *string {
	return &s
}

func ptrInt64SqlserverTde(v int64) *int64 {
	return &v
}

// TestSqlserverInstanceTde_ReadNewFields tests Read backfills key fields from TDEConfig.
func TestSqlserverInstanceTde_ReadNewFields(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	sqlserverClient := &sqlserverv20180328.Client{}
	patches.ApplyMethodReturn(newMockMetaForSqlserverTde().client, "UseSqlserverClient", sqlserverClient)

	patches.ApplyMethodFunc(sqlserverClient, "DescribeDBInstancesAttribute", func(request *sqlserverv20180328.DescribeDBInstancesAttributeRequest) (*sqlserverv20180328.DescribeDBInstancesAttributeResponse, error) {
		resp := sqlserverv20180328.NewDescribeDBInstancesAttributeResponse()
		resp.Response = &sqlserverv20180328.DescribeDBInstancesAttributeResponseParams{
			InstanceId: ptrStrSqlserverTde("mssql-12345678"),
			TDEConfig: &sqlserverv20180328.TDEConfigAttribute{
				Encryption:             ptrStrSqlserverTde("enable"),
				CertificateAttribution: ptrStrSqlserverTde("kms"),
				CMKId:                  ptrStrSqlserverTde("cmk-12345678"),
				CMKRegion:              ptrStrSqlserverTde("ap-guangzhou"),
			},
			RequestId: ptrStrSqlserverTde("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaForSqlserverTde()
	res := sqlserver.ResourceTencentCloudSqlserverInstanceTDE()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id":             "mssql-12345678",
		"certificate_attribution": "kms",
	})
	d.SetId("mssql-12345678")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "mssql-12345678", d.Get("instance_id"))
	assert.Equal(t, "kms", d.Get("certificate_attribution"))
	assert.Equal(t, "cmk-12345678", d.Get("cmk_id"))
	assert.Equal(t, "ap-guangzhou", d.Get("cmk_region"))
}

// TestSqlserverInstanceTde_ReadNilTDEConfig tests Read tolerates a nil TDEConfig.
func TestSqlserverInstanceTde_ReadNilTDEConfig(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	sqlserverClient := &sqlserverv20180328.Client{}
	patches.ApplyMethodReturn(newMockMetaForSqlserverTde().client, "UseSqlserverClient", sqlserverClient)

	patches.ApplyMethodFunc(sqlserverClient, "DescribeDBInstancesAttribute", func(request *sqlserverv20180328.DescribeDBInstancesAttributeRequest) (*sqlserverv20180328.DescribeDBInstancesAttributeResponse, error) {
		resp := sqlserverv20180328.NewDescribeDBInstancesAttributeResponse()
		resp.Response = &sqlserverv20180328.DescribeDBInstancesAttributeResponseParams{
			InstanceId: ptrStrSqlserverTde("mssql-12345678"),
			TDEConfig:  nil,
			RequestId:  ptrStrSqlserverTde("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaForSqlserverTde()
	res := sqlserver.ResourceTencentCloudSqlserverInstanceTDE()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id":             "mssql-12345678",
		"certificate_attribution": "self",
	})
	d.SetId("mssql-12345678")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "mssql-12345678", d.Get("instance_id"))
	assert.Equal(t, "", d.Get("cmk_id"))
	assert.Equal(t, "", d.Get("cmk_region"))
}

// TestSqlserverInstanceTde_ReadNilResponse tests Read handles an API error.
func TestSqlserverInstanceTde_ReadNilResponse(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	sqlserverClient := &sqlserverv20180328.Client{}
	patches.ApplyMethodReturn(newMockMetaForSqlserverTde().client, "UseSqlserverClient", sqlserverClient)

	patches.ApplyMethodFunc(sqlserverClient, "DescribeDBInstancesAttribute", func(request *sqlserverv20180328.DescribeDBInstancesAttributeRequest) (*sqlserverv20180328.DescribeDBInstancesAttributeResponse, error) {
		return nil, fmt.Errorf("[TencentCloudSDKError] Code=ResourceNotFound, Message=Instance not found")
	})

	meta := newMockMetaForSqlserverTde()
	res := sqlserver.ResourceTencentCloudSqlserverInstanceTDE()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id":             "mssql-12345678",
		"certificate_attribution": "self",
	})
	d.SetId("mssql-12345678")

	err := res.Read(d, meta)
	assert.Error(t, err)
}

// TestSqlserverInstanceTde_UpdateNewFields tests Update sends key_id/key_region and reads cmk fields back.
func TestSqlserverInstanceTde_UpdateNewFields(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	sqlserverClient := &sqlserverv20180328.Client{}
	patches.ApplyMethodReturn(newMockMetaForSqlserverTde().client, "UseSqlserverClient", sqlserverClient)

	modifyCalled := false
	patches.ApplyMethodFunc(sqlserverClient, "ModifyInstanceEncryptAttributes", func(request *sqlserverv20180328.ModifyInstanceEncryptAttributesRequest) (*sqlserverv20180328.ModifyInstanceEncryptAttributesResponse, error) {
		assert.Equal(t, "mssql-12345678", *request.InstanceId)
		assert.Equal(t, "kms", *request.CertificateAttribution)
		assert.NotNil(t, request.KeyId)
		assert.Equal(t, "cmk-12345678", *request.KeyId)
		assert.NotNil(t, request.KeyRegion)
		assert.Equal(t, "ap-guangzhou", *request.KeyRegion)
		modifyCalled = true
		resp := sqlserverv20180328.NewModifyInstanceEncryptAttributesResponse()
		resp.Response = &sqlserverv20180328.ModifyInstanceEncryptAttributesResponseParams{
			FlowId:    ptrInt64SqlserverTde(12345),
			RequestId: ptrStrSqlserverTde("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(sqlserverClient, "DescribeFlowStatus", func(request *sqlserverv20180328.DescribeFlowStatusRequest) (*sqlserverv20180328.DescribeFlowStatusResponse, error) {
		resp := sqlserverv20180328.NewDescribeFlowStatusResponse()
		resp.Response = &sqlserverv20180328.DescribeFlowStatusResponseParams{
			Status:    ptrInt64SqlserverTde(0),
			RequestId: ptrStrSqlserverTde("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(sqlserverClient, "DescribeDBInstancesAttribute", func(request *sqlserverv20180328.DescribeDBInstancesAttributeRequest) (*sqlserverv20180328.DescribeDBInstancesAttributeResponse, error) {
		resp := sqlserverv20180328.NewDescribeDBInstancesAttributeResponse()
		resp.Response = &sqlserverv20180328.DescribeDBInstancesAttributeResponseParams{
			InstanceId: ptrStrSqlserverTde("mssql-12345678"),
			TDEConfig: &sqlserverv20180328.TDEConfigAttribute{
				Encryption:             ptrStrSqlserverTde("enable"),
				CertificateAttribution: ptrStrSqlserverTde("kms"),
				CMKId:                  ptrStrSqlserverTde("cmk-12345678"),
				CMKRegion:              ptrStrSqlserverTde("ap-guangzhou"),
			},
			RequestId: ptrStrSqlserverTde("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaForSqlserverTde()
	res := sqlserver.ResourceTencentCloudSqlserverInstanceTDE()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id":             "mssql-12345678",
		"certificate_attribution": "kms",
		"key_id":                  "cmk-12345678",
		"key_region":              "ap-guangzhou",
	})
	d.SetId("mssql-12345678")

	err := res.Update(d, meta)
	assert.NoError(t, err)
	assert.True(t, modifyCalled)
	assert.Equal(t, "cmk-12345678", d.Get("cmk_id"))
	assert.Equal(t, "ap-guangzhou", d.Get("cmk_region"))
}
