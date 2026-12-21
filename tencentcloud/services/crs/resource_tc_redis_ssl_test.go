package crs_test

import (
	"testing"

	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	redis "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/redis/v20180412"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	svccrs "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/crs"
)

// go test -i; go test -test.run TestAccTencentCloudRedisSslResource_basic -v
func TestAccTencentCloudRedisSslResource_basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tcacctest.AccPreCheck(t)
		},
		Providers: tcacctest.AccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccRedisSsl,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("tencentcloud_redis_ssl.ssl", "id"),
					resource.TestCheckResourceAttrSet("tencentcloud_redis_ssl.ssl", "instance_id"),
					resource.TestCheckResourceAttr("tencentcloud_redis_ssl.ssl", "ssl_config", "enabled"),
				),
			},
			{
				ResourceName:      "tencentcloud_redis_ssl.ssl",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccRedisSslUpdate,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("tencentcloud_redis_ssl.ssl", "id"),
					resource.TestCheckResourceAttrSet("tencentcloud_redis_ssl.ssl", "instance_id"),
					resource.TestCheckResourceAttr("tencentcloud_redis_ssl.ssl", "ssl_config", "disabled"),
				),
			},
		},
	})
}

const testAccRedisSslVar = `
data "tencentcloud_redis_zone_config" "zone" {
  type_id = 7
}

resource "tencentcloud_vpc" "vpc" {
  cidr_block = "10.0.0.0/16"
  name       = "tf_redis_vpc"
}

resource "tencentcloud_subnet" "subnet" {
  vpc_id            = tencentcloud_vpc.vpc.id
  availability_zone = data.tencentcloud_redis_zone_config.zone.list[1].zone
  name              = "tf_redis_subnet"
  cidr_block        = "10.0.1.0/24"
}

resource "tencentcloud_redis_instance" "foo" {
  availability_zone  = data.tencentcloud_redis_zone_config.zone.list[1].zone
  type_id            = data.tencentcloud_redis_zone_config.zone.list[1].type_id
  password           = "test12345789"
  mem_size           = 8192
  redis_shard_num    = data.tencentcloud_redis_zone_config.zone.list[1].redis_shard_nums[0]
  redis_replicas_num = data.tencentcloud_redis_zone_config.zone.list[1].redis_replicas_nums[0]
  name               = "terrform_test"
  port               = 6379
  vpc_id             = tencentcloud_vpc.vpc.id
  subnet_id          = tencentcloud_subnet.subnet.id
}
`

const testAccRedisSsl = testAccRedisSslVar + `

resource "tencentcloud_redis_ssl" "ssl" {
	instance_id = tencentcloud_redis_instance.foo.id
	ssl_config = "enabled"
  }

`

const testAccRedisSslUpdate = testAccRedisSslVar + `

resource "tencentcloud_redis_ssl" "ssl" {
	instance_id = tencentcloud_redis_instance.foo.id
	ssl_config = "disabled"
  }

`

// mockMetaForRedisSsl implements tccommon.ProviderMeta

type mockMetaForRedisSsl struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaForRedisSsl) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaForRedisSsl{}

func newMockMetaForRedisSsl() *mockMetaForRedisSsl {
	return &mockMetaForRedisSsl{client: &connectivity.TencentCloudClient{}}
}

func ptrBoolRedisSsl(v bool) *bool {
	return &v
}

func ptrInt64RedisSsl(v int64) *int64 {
	return &v
}

func ptrUint64RedisSsl(v uint64) *uint64 {
	return &v
}

func ptrStrRedisSsl(v string) *string {
	return &v
}

// go test ./tencentcloud/services/crs/ -run "TestRedisSsl" -v -count=1 -gcflags="all=-l"

// TestRedisSsl_Schema tests the schema definition
func TestRedisSsl_Schema(t *testing.T) {
	res := svccrs.ResourceTencentCloudRedisSsl()

	assert.NotNil(t, res)
	assert.NotNil(t, res.Importer)

	assert.Contains(t, res.Schema, "instance_id")
	assert.True(t, res.Schema["instance_id"].Required)
	assert.True(t, res.Schema["instance_id"].ForceNew)

	assert.Contains(t, res.Schema, "ssl_config")
	assert.True(t, res.Schema["ssl_config"].Required)

	for _, field := range []string{"address_type", "cert_source", "cert_id", "ssl_min_version", "encryption_mode"} {
		assert.Contains(t, res.Schema, field)
		assert.True(t, res.Schema[field].Optional)
		assert.True(t, res.Schema[field].Computed)
	}
	assert.Equal(t, schema.TypeInt, res.Schema["address_type"].Type)
	assert.Equal(t, schema.TypeInt, res.Schema["cert_source"].Type)
	assert.Equal(t, schema.TypeString, res.Schema["cert_id"].Type)
	assert.Equal(t, schema.TypeString, res.Schema["ssl_min_version"].Type)
	assert.Equal(t, schema.TypeString, res.Schema["encryption_mode"].Type)
}

// TestRedisSsl_Read_Success tests Read populates all newly added fields
func TestRedisSsl_Read_Success(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	redisClient := &redis.Client{}
	patches.ApplyMethodReturn(newMockMetaForRedisSsl().client, "UseRedisClient", redisClient)

	patches.ApplyMethodFunc(redisClient, "DescribeSSLStatus", func(request *redis.DescribeSSLStatusRequest) (*redis.DescribeSSLStatusResponse, error) {
		assert.Equal(t, "crs-cqdfdzvt", *request.InstanceId)
		resp := redis.NewDescribeSSLStatusResponse()
		resp.Response = &redis.DescribeSSLStatusResponseParams{
			SSLConfig:      ptrBoolRedisSsl(true),
			AddressType:    ptrInt64RedisSsl(1),
			CertSource:     ptrUint64RedisSsl(1),
			CertId:         ptrStrRedisSsl("cert-abc123"),
			SSLMinVersion:  ptrStrRedisSsl("TLSv1.2"),
			EncryptionMode: ptrStrRedisSsl("required"),
			RequestId:      ptrStrRedisSsl("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaForRedisSsl()
	res := svccrs.ResourceTencentCloudRedisSsl()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id": "crs-cqdfdzvt",
		"ssl_config":  "enabled",
	})
	d.SetId("crs-cqdfdzvt")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "crs-cqdfdzvt", d.Id())
	assert.Equal(t, "enabled", d.Get("ssl_config"))
	assert.Equal(t, 1, d.Get("address_type"))
	assert.Equal(t, 1, d.Get("cert_source"))
	assert.Equal(t, "cert-abc123", d.Get("cert_id"))
	assert.Equal(t, "TLSv1.2", d.Get("ssl_min_version"))
	assert.Equal(t, "required", d.Get("encryption_mode"))
}

// TestRedisSsl_Read_NilResponse tests Read returns an error when response is nil
func TestRedisSsl_Read_NilResponse(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	redisClient := &redis.Client{}
	patches.ApplyMethodReturn(newMockMetaForRedisSsl().client, "UseRedisClient", redisClient)

	patches.ApplyMethodFunc(redisClient, "DescribeSSLStatus", func(request *redis.DescribeSSLStatusRequest) (*redis.DescribeSSLStatusResponse, error) {
		resp := redis.NewDescribeSSLStatusResponse()
		resp.Response = nil
		return resp, nil
	})

	meta := newMockMetaForRedisSsl()
	res := svccrs.ResourceTencentCloudRedisSsl()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id": "crs-cqdfdzvt",
		"ssl_config":  "enabled",
	})
	d.SetId("crs-cqdfdzvt")

	err := res.Read(d, meta)
	assert.Error(t, err)
	assert.Equal(t, "crs-cqdfdzvt", d.Id())
}

// TestRedisSsl_Read_NilFields tests Read keeps fields unset when optional response fields are nil
func TestRedisSsl_Read_NilFields(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	redisClient := &redis.Client{}
	patches.ApplyMethodReturn(newMockMetaForRedisSsl().client, "UseRedisClient", redisClient)

	patches.ApplyMethodFunc(redisClient, "DescribeSSLStatus", func(request *redis.DescribeSSLStatusRequest) (*redis.DescribeSSLStatusResponse, error) {
		resp := redis.NewDescribeSSLStatusResponse()
		resp.Response = &redis.DescribeSSLStatusResponseParams{
			SSLConfig: ptrBoolRedisSsl(false),
			RequestId: ptrStrRedisSsl("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaForRedisSsl()
	res := svccrs.ResourceTencentCloudRedisSsl()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id": "crs-cqdfdzvt",
		"ssl_config":  "disabled",
	})
	d.SetId("crs-cqdfdzvt")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "disabled", d.Get("ssl_config"))
	assert.Equal(t, 0, d.Get("address_type"))
	assert.Equal(t, "", d.Get("cert_id"))
	assert.Equal(t, "", d.Get("ssl_min_version"))
	assert.Equal(t, "", d.Get("encryption_mode"))
}

// TestRedisSsl_Update_EnablePassesNewFields tests Update sends the new fields to OpenSSL and refreshes
func TestRedisSsl_Update_EnablePassesNewFields(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	redisClient := &redis.Client{}
	patches.ApplyMethodReturn(newMockMetaForRedisSsl().client, "UseRedisClient", redisClient)

	openCalled := false
	patches.ApplyMethodFunc(redisClient, "OpenSSL", func(request *redis.OpenSSLRequest) (*redis.OpenSSLResponse, error) {
		openCalled = true
		assert.Equal(t, "crs-cqdfdzvt", *request.InstanceId)
		assert.Equal(t, int64(1), *request.AddressType)
		assert.Equal(t, int64(1), *request.CertSource)
		assert.Equal(t, "cert-abc123", *request.CertId)
		assert.Equal(t, "TLSv1.2", *request.SSLMinVersion)
		assert.Equal(t, "required", *request.EncryptionMode)
		resp := redis.NewOpenSSLResponse()
		resp.Response = &redis.OpenSSLResponseParams{
			TaskId:    ptrInt64RedisSsl(0),
			RequestId: ptrStrRedisSsl("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(redisClient, "DescribeSSLStatus", func(request *redis.DescribeSSLStatusRequest) (*redis.DescribeSSLStatusResponse, error) {
		resp := redis.NewDescribeSSLStatusResponse()
		resp.Response = &redis.DescribeSSLStatusResponseParams{
			SSLConfig:      ptrBoolRedisSsl(true),
			AddressType:    ptrInt64RedisSsl(1),
			CertSource:     ptrUint64RedisSsl(1),
			CertId:         ptrStrRedisSsl("cert-abc123"),
			SSLMinVersion:  ptrStrRedisSsl("TLSv1.2"),
			EncryptionMode: ptrStrRedisSsl("required"),
			RequestId:      ptrStrRedisSsl("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaForRedisSsl()
	res := svccrs.ResourceTencentCloudRedisSsl()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id":     "crs-cqdfdzvt",
		"ssl_config":      "enabled",
		"address_type":    1,
		"cert_source":     1,
		"cert_id":         "cert-abc123",
		"ssl_min_version": "TLSv1.2",
		"encryption_mode": "required",
	})
	d.SetId("crs-cqdfdzvt")

	err := res.Update(d, meta)
	assert.NoError(t, err)
	assert.True(t, openCalled)
	assert.Equal(t, 1, d.Get("address_type"))
	assert.Equal(t, 1, d.Get("cert_source"))
	assert.Equal(t, "cert-abc123", d.Get("cert_id"))
	assert.Equal(t, "TLSv1.2", d.Get("ssl_min_version"))
	assert.Equal(t, "required", d.Get("encryption_mode"))
}

// TestRedisSsl_Update_DisablePassesAddressType tests Update sends AddressType to CloseSSL
func TestRedisSsl_Update_DisablePassesAddressType(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	redisClient := &redis.Client{}
	patches.ApplyMethodReturn(newMockMetaForRedisSsl().client, "UseRedisClient", redisClient)

	closeCalled := false
	patches.ApplyMethodFunc(redisClient, "CloseSSL", func(request *redis.CloseSSLRequest) (*redis.CloseSSLResponse, error) {
		closeCalled = true
		assert.Equal(t, "crs-cqdfdzvt", *request.InstanceId)
		assert.Equal(t, int64(3), *request.AddressType)
		resp := redis.NewCloseSSLResponse()
		resp.Response = &redis.CloseSSLResponseParams{
			TaskId:    ptrInt64RedisSsl(0),
			RequestId: ptrStrRedisSsl("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(redisClient, "DescribeSSLStatus", func(request *redis.DescribeSSLStatusRequest) (*redis.DescribeSSLStatusResponse, error) {
		resp := redis.NewDescribeSSLStatusResponse()
		resp.Response = &redis.DescribeSSLStatusResponseParams{
			SSLConfig:   ptrBoolRedisSsl(false),
			AddressType: ptrInt64RedisSsl(3),
			RequestId:   ptrStrRedisSsl("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaForRedisSsl()
	res := svccrs.ResourceTencentCloudRedisSsl()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id":  "crs-cqdfdzvt",
		"ssl_config":   "disabled",
		"address_type": 3,
	})
	d.SetId("crs-cqdfdzvt")

	err := res.Update(d, meta)
	assert.NoError(t, err)
	assert.True(t, closeCalled)
	assert.Equal(t, "disabled", d.Get("ssl_config"))
	assert.Equal(t, 3, d.Get("address_type"))
}

// TestRedisSsl_Create_Success tests Create sets ID and delegates to Update
func TestRedisSsl_Create_Success(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	redisClient := &redis.Client{}
	patches.ApplyMethodReturn(newMockMetaForRedisSsl().client, "UseRedisClient", redisClient)

	patches.ApplyMethodFunc(redisClient, "OpenSSL", func(request *redis.OpenSSLRequest) (*redis.OpenSSLResponse, error) {
		assert.Equal(t, "crs-cqdfdzvt", *request.InstanceId)
		assert.Equal(t, int64(0), *request.AddressType)
		resp := redis.NewOpenSSLResponse()
		resp.Response = &redis.OpenSSLResponseParams{
			TaskId:    ptrInt64RedisSsl(0),
			RequestId: ptrStrRedisSsl("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(redisClient, "DescribeSSLStatus", func(request *redis.DescribeSSLStatusRequest) (*redis.DescribeSSLStatusResponse, error) {
		resp := redis.NewDescribeSSLStatusResponse()
		resp.Response = &redis.DescribeSSLStatusResponseParams{
			SSLConfig:   ptrBoolRedisSsl(true),
			AddressType: ptrInt64RedisSsl(0),
			RequestId:   ptrStrRedisSsl("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaForRedisSsl()
	res := svccrs.ResourceTencentCloudRedisSsl()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id":  "crs-cqdfdzvt",
		"ssl_config":   "enabled",
		"address_type": 0,
	})

	err := res.Create(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "crs-cqdfdzvt", d.Id())
	assert.Equal(t, "enabled", d.Get("ssl_config"))
}

// TestRedisSsl_Delete_NoOp tests Delete is a no-op
func TestRedisSsl_Delete_NoOp(t *testing.T) {
	meta := newMockMetaForRedisSsl()
	res := svccrs.ResourceTencentCloudRedisSsl()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id": "crs-cqdfdzvt",
		"ssl_config":  "enabled",
	})
	d.SetId("crs-cqdfdzvt")

	err := res.Delete(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "crs-cqdfdzvt", d.Id())
}
