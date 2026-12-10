package cdwdoris_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	cdwdorisv20211228 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cdwdoris/v20211228"

	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	cdwdoris "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cdwdoris"
)

// go test -i; go test -test.run TestAccTencentCloudNeedFixCdwdorisInstanceResource_basic -v
func TestAccTencentCloudNeedFixCdwdorisInstanceResource_basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tcacctest.AccPreCheck(t)
		},
		Providers: tcacctest.AccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCdwdorisInstance,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("tencentcloud_cdwdoris_instance.example", "id"),
					resource.TestCheckResourceAttrSet("tencentcloud_cdwdoris_instance.example", "zone"),
					resource.TestCheckResourceAttrSet("tencentcloud_cdwdoris_instance.example", "user_vpc_id"),
					resource.TestCheckResourceAttrSet("tencentcloud_cdwdoris_instance.example", "user_subnet_id"),
					resource.TestCheckResourceAttrSet("tencentcloud_cdwdoris_instance.example", "product_version"),
					resource.TestCheckResourceAttrSet("tencentcloud_cdwdoris_instance.example", "instance_name"),
					resource.TestCheckResourceAttrSet("tencentcloud_cdwdoris_instance.example", "doris_user_pwd"),
					resource.TestCheckResourceAttrSet("tencentcloud_cdwdoris_instance.example", "ha_flag"),
					resource.TestCheckResourceAttrSet("tencentcloud_cdwdoris_instance.example", "ha_type"),
					resource.TestCheckResourceAttrSet("tencentcloud_cdwdoris_instance.example", "case_sensitive"),
					resource.TestCheckResourceAttrSet("tencentcloud_cdwdoris_instance.example", "enable_multi_zones"),
				),
			},
		},
	})
}

const testAccCdwdorisInstance = `
# availability zone
variable "availability_zone" {
  default = "ap-guangzhou-6"
}

# create vpc
resource "tencentcloud_vpc" "vpc" {
  name       = "vpc"
  cidr_block = "172.16.0.0/16"
}

# create subnet
resource "tencentcloud_subnet" "subnet" {
  availability_zone = var.availability_zone
  name              = "subnet"
  vpc_id            = tencentcloud_vpc.vpc.id
  cidr_block        = "172.16.0.0/24"
  is_multicast      = false
}

# create POSTPAID instance
resource "tencentcloud_cdwdoris_instance" "example" {
  zone               = var.availability_zone
  user_vpc_id        = tencentcloud_vpc.vpc.id
  user_subnet_id     = tencentcloud_subnet.subnet.id
  product_version    = "2.1"
  instance_name      = "tf-example"
  doris_user_pwd     = "Password@test"
  ha_flag            = true
  ha_type            = 1
  case_sensitive     = 0
  enable_multi_zones = false

  charge_properties {
    charge_type = "POSTPAID_BY_HOUR"
  }

  fe_spec {
    spec_name = "S_4_16_P"
    count     = 3
    disk_size = 200
  }

  be_spec {
    spec_name = "S_4_16_P"
    count     = 3
    disk_size = 200
  }

  tags {
    tag_key   = "createBy"
    tag_value = "Terraform"
  }
}
`

// ---------------------------------------------------------------------------
// shared unit test helpers
// ---------------------------------------------------------------------------

type mockMetaCdwdoris struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaCdwdoris) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaCdwdoris{}

func newMockMetaCdwdoris() *mockMetaCdwdoris {
	return &mockMetaCdwdoris{client: &connectivity.TencentCloudClient{}}
}

func ptrStringCdwdoris(s string) *string {
	return &s
}

func ptrInt64Cdwdoris(i int64) *int64 {
	return &i
}

func TestAccCdwdorisInstance_CreateWithIsSsc(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	cdwdorisClient := &cdwdorisv20211228.Client{}
	patches.ApplyMethodReturn(newMockMetaCdwdoris().client, "UseCdwdorisV20211228Client", cdwdorisClient)

	// Mock CreateInstanceNewWithContext - verify IsSSC is passed
	patches.ApplyMethodFunc(cdwdorisClient, "CreateInstanceNewWithContext", func(_ context.Context, request *cdwdorisv20211228.CreateInstanceNewRequest) (*cdwdorisv20211228.CreateInstanceNewResponse, error) {
		assert.NotNil(t, request.IsSSC)
		assert.True(t, *request.IsSSC)
		instanceId := "cdwdoris-test-123"
		resp := cdwdorisv20211228.NewCreateInstanceNewResponse()
		resp.Response = &cdwdorisv20211228.CreateInstanceNewResponseParams{
			InstanceId: &instanceId,
			RequestId:  ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	// Mock DescribeInstanceStateWithContext - for wait loop
	patches.ApplyMethodFunc(cdwdorisClient, "DescribeInstanceStateWithContext", func(_ context.Context, request *cdwdorisv20211228.DescribeInstanceStateRequest) (*cdwdorisv20211228.DescribeInstanceStateResponse, error) {
		state := "Serving"
		resp := cdwdorisv20211228.NewDescribeInstanceStateResponse()
		resp.Response = &cdwdorisv20211228.DescribeInstanceStateResponseParams{
			InstanceState: &state,
			RequestId:     ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	// Mock CdwdorisService.DescribeCdwdorisInstanceById for Read
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.InstanceInfo, error) {
		assert.Equal(t, "cdwdoris-test-123", instanceId)
		return &cdwdorisv20211228.InstanceInfo{
			InstanceId:   ptrStringCdwdoris("cdwdoris-test-123"),
			InstanceName: ptrStringCdwdoris("tf-example"),
			Version:      ptrStringCdwdoris("2.1"),
			Zone:         ptrStringCdwdoris("ap-guangzhou-6"),
			VpcId:        ptrStringCdwdoris("vpc-test"),
			SubnetId:     ptrStringCdwdoris("subnet-test"),
			HA:           ptrStringCdwdoris("true"),
			HaType:       ptrInt64Cdwdoris(1),
		}, nil
	})

	// Mock CdwdorisService.DescribeCdwdorisWorkloadGroupsById for Read
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisWorkloadGroupsById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.DescribeWorkloadGroupResponseParams, error) {
		assert.Equal(t, "cdwdoris-test-123", instanceId)
		return &cdwdorisv20211228.DescribeWorkloadGroupResponseParams{
			Status: ptrStringCdwdoris("close"),
		}, nil
	})

	meta := newMockMetaCdwdoris()
	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone":                  "ap-guangzhou-6",
		"user_vpc_id":           "vpc-test",
		"user_subnet_id":        "subnet-test",
		"product_version":       "2.1",
		"instance_name":         "tf-example",
		"doris_user_pwd":        "Password@test",
		"ha_flag":               true,
		"ha_type":               1,
		"case_sensitive":        0,
		"enable_multi_zones":    false,
		"is_ssc":                true,
		"workload_group_status": "close",
		"charge_properties": []interface{}{
			map[string]interface{}{
				"charge_type": "POSTPAID_BY_HOUR",
			},
		},
		"fe_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
		"be_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
	})

	err := res.Create(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "cdwdoris-test-123", d.Id())
}

func TestAccCdwdorisInstance_CreateWithoutIsSsc(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	cdwdorisClient := &cdwdorisv20211228.Client{}
	patches.ApplyMethodReturn(newMockMetaCdwdoris().client, "UseCdwdorisV20211228Client", cdwdorisClient)

	// Mock CreateInstanceNewWithContext - verify IsSSC is NOT set
	patches.ApplyMethodFunc(cdwdorisClient, "CreateInstanceNewWithContext", func(_ context.Context, request *cdwdorisv20211228.CreateInstanceNewRequest) (*cdwdorisv20211228.CreateInstanceNewResponse, error) {
		assert.Nil(t, request.IsSSC, "IsSSC should be nil when is_ssc is not set")
		instanceId := "cdwdoris-test-456"
		resp := cdwdorisv20211228.NewCreateInstanceNewResponse()
		resp.Response = &cdwdorisv20211228.CreateInstanceNewResponseParams{
			InstanceId: &instanceId,
			RequestId:  ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	// Mock DescribeInstanceStateWithContext - for wait loop
	patches.ApplyMethodFunc(cdwdorisClient, "DescribeInstanceStateWithContext", func(_ context.Context, request *cdwdorisv20211228.DescribeInstanceStateRequest) (*cdwdorisv20211228.DescribeInstanceStateResponse, error) {
		state := "Serving"
		resp := cdwdorisv20211228.NewDescribeInstanceStateResponse()
		resp.Response = &cdwdorisv20211228.DescribeInstanceStateResponseParams{
			InstanceState: &state,
			RequestId:     ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	// Mock CdwdorisService.DescribeCdwdorisInstanceById for Read
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.InstanceInfo, error) {
		return &cdwdorisv20211228.InstanceInfo{
			InstanceId:   ptrStringCdwdoris("cdwdoris-test-456"),
			InstanceName: ptrStringCdwdoris("tf-example"),
			Version:      ptrStringCdwdoris("2.1"),
			Zone:         ptrStringCdwdoris("ap-guangzhou-6"),
			VpcId:        ptrStringCdwdoris("vpc-test"),
			SubnetId:     ptrStringCdwdoris("subnet-test"),
			HA:           ptrStringCdwdoris("true"),
			HaType:       ptrInt64Cdwdoris(1),
		}, nil
	})

	// Mock CdwdorisService.DescribeCdwdorisWorkloadGroupsById for Read
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisWorkloadGroupsById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.DescribeWorkloadGroupResponseParams, error) {
		return &cdwdorisv20211228.DescribeWorkloadGroupResponseParams{
			Status: ptrStringCdwdoris("close"),
		}, nil
	})

	meta := newMockMetaCdwdoris()
	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone":                  "ap-guangzhou-6",
		"user_vpc_id":           "vpc-test",
		"user_subnet_id":        "subnet-test",
		"product_version":       "2.1",
		"instance_name":         "tf-example",
		"doris_user_pwd":        "Password@test",
		"ha_flag":               true,
		"ha_type":               1,
		"case_sensitive":        0,
		"enable_multi_zones":    false,
		"workload_group_status": "close",
		"charge_properties": []interface{}{
			map[string]interface{}{
				"charge_type": "POSTPAID_BY_HOUR",
			},
		},
		"fe_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
		"be_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
	})

	err := res.Create(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "cdwdoris-test-456", d.Id())
}

func TestAccCdwdorisInstance_UpdateIsSscError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaCdwdoris()
	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone":                  "ap-guangzhou-6",
		"user_vpc_id":           "vpc-test",
		"user_subnet_id":        "subnet-test",
		"product_version":       "2.1",
		"instance_name":         "tf-example",
		"doris_user_pwd":        "Password@test",
		"ha_flag":               true,
		"ha_type":               1,
		"case_sensitive":        0,
		"enable_multi_zones":    false,
		"is_ssc":                true,
		"workload_group_status": "close",
		"charge_properties": []interface{}{
			map[string]interface{}{
				"charge_type": "POSTPAID_BY_HOUR",
			},
		},
		"fe_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
		"be_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
	})
	d.SetId("cdwdoris-test-789")

	// Mock HasChange to simulate that is_ssc is being changed
	patches.ApplyMethodFunc(d, "HasChange", func(key string) bool {
		return key == "is_ssc"
	})

	err := res.Update(d, meta)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "argument `is_ssc` cannot be changed")
}

func TestAccCdwdorisInstance_CreateWithDiskEncrypt(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	cdwdorisClient := &cdwdorisv20211228.Client{}
	patches.ApplyMethodReturn(newMockMetaCdwdoris().client, "UseCdwdorisV20211228Client", cdwdorisClient)

	// Mock CreateInstanceNewWithContext - verify DiskEncrypt is passed
	patches.ApplyMethodFunc(cdwdorisClient, "CreateInstanceNewWithContext", func(_ context.Context, request *cdwdorisv20211228.CreateInstanceNewRequest) (*cdwdorisv20211228.CreateInstanceNewResponse, error) {
		assert.NotNil(t, request.DiskEncrypt)
		assert.Equal(t, int64(1), *request.DiskEncrypt)
		instanceId := "cdwdoris-disk-encrypt-123"
		resp := cdwdorisv20211228.NewCreateInstanceNewResponse()
		resp.Response = &cdwdorisv20211228.CreateInstanceNewResponseParams{
			InstanceId: &instanceId,
			RequestId:  ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	// Mock DescribeInstanceStateWithContext - for wait loop
	patches.ApplyMethodFunc(cdwdorisClient, "DescribeInstanceStateWithContext", func(_ context.Context, request *cdwdorisv20211228.DescribeInstanceStateRequest) (*cdwdorisv20211228.DescribeInstanceStateResponse, error) {
		state := "Serving"
		resp := cdwdorisv20211228.NewDescribeInstanceStateResponse()
		resp.Response = &cdwdorisv20211228.DescribeInstanceStateResponseParams{
			InstanceState: &state,
			RequestId:     ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	// Mock CdwdorisService.DescribeCdwdorisInstanceById for Read - return Encrypt on MasterSummary
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.InstanceInfo, error) {
		assert.Equal(t, "cdwdoris-disk-encrypt-123", instanceId)
		return &cdwdorisv20211228.InstanceInfo{
			InstanceId:   ptrStringCdwdoris("cdwdoris-disk-encrypt-123"),
			InstanceName: ptrStringCdwdoris("tf-example"),
			Version:      ptrStringCdwdoris("2.1"),
			Zone:         ptrStringCdwdoris("ap-guangzhou-6"),
			VpcId:        ptrStringCdwdoris("vpc-test"),
			SubnetId:     ptrStringCdwdoris("subnet-test"),
			HA:           ptrStringCdwdoris("true"),
			HaType:       ptrInt64Cdwdoris(1),
			MasterSummary: &cdwdorisv20211228.NodesSummary{
				Spec:     ptrStringCdwdoris("S_4_16_P"),
				NodeSize: ptrInt64Cdwdoris(3),
				Disk:     ptrInt64Cdwdoris(200),
				Encrypt:  ptrInt64Cdwdoris(1),
			},
			CoreSummary: &cdwdorisv20211228.NodesSummary{
				Spec:     ptrStringCdwdoris("S_4_16_P"),
				NodeSize: ptrInt64Cdwdoris(3),
				Disk:     ptrInt64Cdwdoris(200),
				Encrypt:  ptrInt64Cdwdoris(1),
			},
		}, nil
	})

	// Mock CdwdorisService.DescribeCdwdorisWorkloadGroupsById for Read
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisWorkloadGroupsById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.DescribeWorkloadGroupResponseParams, error) {
		return &cdwdorisv20211228.DescribeWorkloadGroupResponseParams{
			Status: ptrStringCdwdoris("close"),
		}, nil
	})

	meta := newMockMetaCdwdoris()
	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone":                  "ap-guangzhou-6",
		"user_vpc_id":           "vpc-test",
		"user_subnet_id":        "subnet-test",
		"product_version":       "2.1",
		"instance_name":         "tf-example",
		"doris_user_pwd":        "Password@test",
		"ha_flag":               true,
		"ha_type":               1,
		"case_sensitive":        0,
		"enable_multi_zones":    false,
		"disk_encrypt":          1,
		"workload_group_status": "close",
		"charge_properties": []interface{}{
			map[string]interface{}{
				"charge_type": "POSTPAID_BY_HOUR",
			},
		},
		"fe_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
		"be_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
	})

	err := res.Create(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "cdwdoris-disk-encrypt-123", d.Id())
	assert.Equal(t, 1, d.Get("disk_encrypt"))
}

func TestAccCdwdorisInstance_CreateWithoutDiskEncrypt(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	cdwdorisClient := &cdwdorisv20211228.Client{}
	patches.ApplyMethodReturn(newMockMetaCdwdoris().client, "UseCdwdorisV20211228Client", cdwdorisClient)

	// Mock CreateInstanceNewWithContext - verify DiskEncrypt is NOT set
	patches.ApplyMethodFunc(cdwdorisClient, "CreateInstanceNewWithContext", func(_ context.Context, request *cdwdorisv20211228.CreateInstanceNewRequest) (*cdwdorisv20211228.CreateInstanceNewResponse, error) {
		assert.Nil(t, request.DiskEncrypt, "DiskEncrypt should be nil when disk_encrypt is not set")
		instanceId := "cdwdoris-disk-encrypt-456"
		resp := cdwdorisv20211228.NewCreateInstanceNewResponse()
		resp.Response = &cdwdorisv20211228.CreateInstanceNewResponseParams{
			InstanceId: &instanceId,
			RequestId:  ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	// Mock DescribeInstanceStateWithContext - for wait loop
	patches.ApplyMethodFunc(cdwdorisClient, "DescribeInstanceStateWithContext", func(_ context.Context, request *cdwdorisv20211228.DescribeInstanceStateRequest) (*cdwdorisv20211228.DescribeInstanceStateResponse, error) {
		state := "Serving"
		resp := cdwdorisv20211228.NewDescribeInstanceStateResponse()
		resp.Response = &cdwdorisv20211228.DescribeInstanceStateResponseParams{
			InstanceState: &state,
			RequestId:     ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	// Mock CdwdorisService.DescribeCdwdorisInstanceById for Read - no Encrypt returned
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.InstanceInfo, error) {
		return &cdwdorisv20211228.InstanceInfo{
			InstanceId:   ptrStringCdwdoris("cdwdoris-disk-encrypt-456"),
			InstanceName: ptrStringCdwdoris("tf-example"),
			Version:      ptrStringCdwdoris("2.1"),
			Zone:         ptrStringCdwdoris("ap-guangzhou-6"),
			VpcId:        ptrStringCdwdoris("vpc-test"),
			SubnetId:     ptrStringCdwdoris("subnet-test"),
			HA:           ptrStringCdwdoris("true"),
			HaType:       ptrInt64Cdwdoris(1),
		}, nil
	})

	// Mock CdwdorisService.DescribeCdwdorisWorkloadGroupsById for Read
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisWorkloadGroupsById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.DescribeWorkloadGroupResponseParams, error) {
		return &cdwdorisv20211228.DescribeWorkloadGroupResponseParams{
			Status: ptrStringCdwdoris("close"),
		}, nil
	})

	meta := newMockMetaCdwdoris()
	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone":                  "ap-guangzhou-6",
		"user_vpc_id":           "vpc-test",
		"user_subnet_id":        "subnet-test",
		"product_version":       "2.1",
		"instance_name":         "tf-example",
		"doris_user_pwd":        "Password@test",
		"ha_flag":               true,
		"ha_type":               1,
		"case_sensitive":        0,
		"enable_multi_zones":    false,
		"workload_group_status": "close",
		"charge_properties": []interface{}{
			map[string]interface{}{
				"charge_type": "POSTPAID_BY_HOUR",
			},
		},
		"fe_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
		"be_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
	})

	err := res.Create(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "cdwdoris-disk-encrypt-456", d.Id())
}

func TestAccCdwdorisInstance_ReadEncryptFromCoreSummary(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	// Mock CdwdorisService.DescribeCdwdorisInstanceById - MasterSummary nil, Encrypt only on CoreSummary
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.InstanceInfo, error) {
		return &cdwdorisv20211228.InstanceInfo{
			InstanceId:   ptrStringCdwdoris("cdwdoris-encrypt-789"),
			InstanceName: ptrStringCdwdoris("tf-example"),
			Version:      ptrStringCdwdoris("2.1"),
			Zone:         ptrStringCdwdoris("ap-guangzhou-6"),
			VpcId:        ptrStringCdwdoris("vpc-test"),
			SubnetId:     ptrStringCdwdoris("subnet-test"),
			HA:           ptrStringCdwdoris("true"),
			HaType:       ptrInt64Cdwdoris(1),
			CoreSummary: &cdwdorisv20211228.NodesSummary{
				Encrypt: ptrInt64Cdwdoris(1),
			},
		}, nil
	})

	// Mock CdwdorisService.DescribeCdwdorisWorkloadGroupsById for Read
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisWorkloadGroupsById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.DescribeWorkloadGroupResponseParams, error) {
		return &cdwdorisv20211228.DescribeWorkloadGroupResponseParams{
			Status: ptrStringCdwdoris("close"),
		}, nil
	})

	meta := newMockMetaCdwdoris()
	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone":                  "ap-guangzhou-6",
		"ha_flag":               true,
		"ha_type":               1,
		"case_sensitive":        0,
		"enable_multi_zones":    false,
		"workload_group_status": "close",
		"fe_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
		"be_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
	})
	d.SetId("cdwdoris-encrypt-789")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, 1, d.Get("disk_encrypt"))
}

func TestAccCdwdorisInstance_ReadEip(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	// Mock CdwdorisService.DescribeCdwdorisInstanceById - with Eip returned
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.InstanceInfo, error) {
		assert.Equal(t, "cdwdoris-eip-123", instanceId)
		return &cdwdorisv20211228.InstanceInfo{
			InstanceId:   ptrStringCdwdoris("cdwdoris-eip-123"),
			InstanceName: ptrStringCdwdoris("tf-example"),
			Version:      ptrStringCdwdoris("2.1"),
			Zone:         ptrStringCdwdoris("ap-guangzhou-6"),
			VpcId:        ptrStringCdwdoris("vpc-test"),
			SubnetId:     ptrStringCdwdoris("subnet-test"),
			HA:           ptrStringCdwdoris("true"),
			HaType:       ptrInt64Cdwdoris(1),
			Eip:          ptrStringCdwdoris("10.0.0.1"),
		}, nil
	})

	// Mock CdwdorisService.DescribeCdwdorisWorkloadGroupsById for Read
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisWorkloadGroupsById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.DescribeWorkloadGroupResponseParams, error) {
		return &cdwdorisv20211228.DescribeWorkloadGroupResponseParams{
			Status: ptrStringCdwdoris("close"),
		}, nil
	})

	meta := newMockMetaCdwdoris()
	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone":                  "ap-guangzhou-6",
		"ha_flag":               true,
		"ha_type":               1,
		"case_sensitive":        0,
		"enable_multi_zones":    false,
		"workload_group_status": "close",
		"fe_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
		"be_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
	})
	d.SetId("cdwdoris-eip-123")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "10.0.0.1", d.Get("eip"))
}

func TestAccCdwdorisInstance_ReadEipNilResponse(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	// Mock CdwdorisService.DescribeCdwdorisInstanceById - Eip nil (not assigned)
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.InstanceInfo, error) {
		assert.Equal(t, "cdwdoris-eip-nil-123", instanceId)
		return &cdwdorisv20211228.InstanceInfo{
			InstanceId:   ptrStringCdwdoris("cdwdoris-eip-nil-123"),
			InstanceName: ptrStringCdwdoris("tf-example"),
			Version:      ptrStringCdwdoris("2.1"),
			Zone:         ptrStringCdwdoris("ap-guangzhou-6"),
			VpcId:        ptrStringCdwdoris("vpc-test"),
			SubnetId:     ptrStringCdwdoris("subnet-test"),
			HA:           ptrStringCdwdoris("true"),
			HaType:       ptrInt64Cdwdoris(1),
		}, nil
	})

	// Mock CdwdorisService.DescribeCdwdorisWorkloadGroupsById for Read
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisWorkloadGroupsById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.DescribeWorkloadGroupResponseParams, error) {
		return &cdwdorisv20211228.DescribeWorkloadGroupResponseParams{
			Status: ptrStringCdwdoris("close"),
		}, nil
	})

	meta := newMockMetaCdwdoris()
	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone":                  "ap-guangzhou-6",
		"ha_flag":               true,
		"ha_type":               1,
		"case_sensitive":        0,
		"enable_multi_zones":    false,
		"workload_group_status": "close",
		"fe_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
		"be_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
	})
	d.SetId("cdwdoris-eip-nil-123")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "", d.Get("eip"))
}

func TestAccCdwdorisInstance_UpdateDiskEncryptError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaCdwdoris()
	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone":                  "ap-guangzhou-6",
		"user_vpc_id":           "vpc-test",
		"user_subnet_id":        "subnet-test",
		"product_version":       "2.1",
		"instance_name":         "tf-example",
		"doris_user_pwd":        "Password@test",
		"ha_flag":               true,
		"ha_type":               1,
		"case_sensitive":        0,
		"enable_multi_zones":    false,
		"disk_encrypt":          1,
		"workload_group_status": "close",
		"charge_properties": []interface{}{
			map[string]interface{}{
				"charge_type": "POSTPAID_BY_HOUR",
			},
		},
		"fe_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
		"be_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
			},
		},
	})
	d.SetId("cdwdoris-disk-encrypt-000")

	// Mock HasChange to simulate that disk_encrypt is being changed
	patches.ApplyMethodFunc(d, "HasChange", func(key string) bool {
		return key == "disk_encrypt"
	})

	err := res.Update(d, meta)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "argument `disk_encrypt` cannot be changed")
}

// ---------------------------------------------------------------------------
// fe_spec / be_spec scale out, scale in and modify
// ---------------------------------------------------------------------------

// specAttrMap builds the flat state attribute map for one spec (fe_spec/be_spec).
func specAttrMap(prefix, specName string, count int) map[string]string {
	return map[string]string{
		prefix + ".#":             "1",
		prefix + ".0.count":       strconvInt(count),
		prefix + ".0.spec_name":   specName,
		prefix + ".0.disk_size":   "200",
		prefix + ".0.del_hosts.#": "0",
	}
}

func strconvInt(i int) string {
	return fmt.Sprintf("%d", i)
}

// specDiff builds an InstanceDiff that changes one spec's count (and optionally
// spec_name / del_hosts) from the old value to the new value.
func specDiff(prefix, oldSpecName, newSpecName string, oldCount, newCount int, newDelHosts []string) *terraform.InstanceDiff {
	diff := terraform.NewInstanceDiff()
	diff.Attributes[prefix+".#"] = &terraform.ResourceAttrDiff{Old: "1", New: "1"}
	diff.Attributes[prefix+".0.disk_size"] = &terraform.ResourceAttrDiff{Old: "200", New: "200"}
	diff.Attributes[prefix+".0.spec_name"] = &terraform.ResourceAttrDiff{Old: oldSpecName, New: newSpecName}
	diff.Attributes[prefix+".0.count"] = &terraform.ResourceAttrDiff{Old: strconvInt(oldCount), New: strconvInt(newCount)}
	delHostsNew := "0"
	if len(newDelHosts) > 0 {
		delHostsNew = strconvInt(len(newDelHosts))
	}
	diff.Attributes[prefix+".0.del_hosts.#"] = &terraform.ResourceAttrDiff{Old: "0", New: delHostsNew}
	for i, ip := range newDelHosts {
		diff.Attributes[prefix+".0.del_hosts."+strconvInt(i)] = &terraform.ResourceAttrDiff{Old: "", New: ip}
	}
	return diff
}

func specDiffMeta() map[string]interface{} {
	timeout := &schema.ResourceTimeout{Update: ptrDuration(10 * time.Minute)}
	meta := map[string]interface{}{}
	_ = timeout.DiffEncode(&terraform.InstanceDiff{Meta: meta})
	return meta
}

func ptrDuration(d time.Duration) *time.Duration {
	return &d
}

func mockSpecUpdateApis(patches *gomonkey.Patches, scaleOutCalled, reduceCalled, scaleUpCalled *bool,
	capturedDelHosts *[]*string, capturedType *string, capturedNodeCount *uint64, capturedSpecName *string,
	nodes []*cdwdorisv20211228.InstanceNode) {

	cdwdorisClient := &cdwdorisv20211228.Client{}
	patches.ApplyMethodReturn(newMockMetaCdwdoris().client, "UseCdwdorisV20211228Client", cdwdorisClient)

	patches.ApplyMethodFunc(cdwdorisClient, "ScaleOutInstanceWithContext", func(_ context.Context, request *cdwdorisv20211228.ScaleOutInstanceRequest) (*cdwdorisv20211228.ScaleOutInstanceResponse, error) {
		*scaleOutCalled = true
		*capturedType = *request.Type
		*capturedNodeCount = *request.NodeCount
		flowId := "flow-1"
		resp := cdwdorisv20211228.NewScaleOutInstanceResponse()
		resp.Response = &cdwdorisv20211228.ScaleOutInstanceResponseParams{
			FlowId:    &flowId,
			RequestId: ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(cdwdorisClient, "ReduceInstanceWithContext", func(_ context.Context, request *cdwdorisv20211228.ReduceInstanceRequest) (*cdwdorisv20211228.ReduceInstanceResponse, error) {
		*reduceCalled = true
		*capturedDelHosts = request.DelHosts
		*capturedType = *request.Type
		flowId := "flow-1"
		resp := cdwdorisv20211228.NewReduceInstanceResponse()
		resp.Response = &cdwdorisv20211228.ReduceInstanceResponseParams{
			FlowId:    &flowId,
			RequestId: ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(cdwdorisClient, "ScaleUpInstanceWithContext", func(_ context.Context, request *cdwdorisv20211228.ScaleUpInstanceRequest) (*cdwdorisv20211228.ScaleUpInstanceResponse, error) {
		*scaleUpCalled = true
		*capturedSpecName = *request.SpecName
		*capturedType = *request.Type
		flowId := "flow-1"
		resp := cdwdorisv20211228.NewScaleUpInstanceResponse()
		resp.Response = &cdwdorisv20211228.ScaleUpInstanceResponseParams{
			FlowId:    &flowId,
			RequestId: ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	// wait loop after spec change
	patches.ApplyMethodFunc(cdwdorisClient, "DescribeInstanceStateWithContext", func(_ context.Context, request *cdwdorisv20211228.DescribeInstanceStateRequest) (*cdwdorisv20211228.DescribeInstanceStateResponse, error) {
		state := "Serving"
		resp := cdwdorisv20211228.NewDescribeInstanceStateResponse()
		resp.Response = &cdwdorisv20211228.DescribeInstanceStateResponseParams{
			InstanceState: &state,
			RequestId:     ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	if nodes != nil {
		patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceNodesByFilter", func(_ context.Context, param map[string]interface{}) ([]*cdwdorisv20211228.InstanceNode, []*string, error) {
			return nodes, nil, nil
		})
	}

	// final Read inside Update: return empty info so the in-memory state stays untouched
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.InstanceInfo, error) {
		return &cdwdorisv20211228.InstanceInfo{}, nil
	})

	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisWorkloadGroupsById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.DescribeWorkloadGroupResponseParams, error) {
		return &cdwdorisv20211228.DescribeWorkloadGroupResponseParams{}, nil
	})
}

// applySpecUpdate drives one spec change through the real Resource.Apply path,
// so Update sees a genuine ResourceData (real GetChange/HasChange/timeouts).
func applySpecUpdate(t *testing.T, res *schema.Resource, key, oldSpecName, newSpecName string, oldCount, newCount int, newDelHosts []string) *terraform.InstanceState {
	oldState := &terraform.InstanceState{
		ID:         "cdwdoris-spec-123",
		Attributes: specAttrMap(key, oldSpecName, oldCount),
	}
	diff := specDiff(key, oldSpecName, newSpecName, oldCount, newCount, newDelHosts)
	diff.Meta = specDiffMeta()

	newState, diags := res.Apply(context.Background(), oldState, diff, newMockMetaCdwdoris())
	assert.False(t, diags.HasError(), "apply diff: %v", diags)
	return newState
}

func TestAccCdwdorisInstance_ScaleOutFeSpec(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, nil, &capturedType, &capturedNodeCount, &capturedSpecName, nil)

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	// old count 3 -> new count 5, spec name unchanged
	applySpecUpdate(t, res, "fe_spec", "S_4_16_P", "S_4_16_P", 3, 5, nil)

	assert.True(t, scaleOutCalled)
	assert.False(t, reduceCalled)
	assert.False(t, scaleUpCalled)
	assert.Equal(t, cdwdoris.SCALE_TYPE_MASTER, capturedType)
	assert.Equal(t, uint64(5), capturedNodeCount)
}

func TestAccCdwdorisInstance_ScaleOutBeSpec(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, nil, &capturedType, &capturedNodeCount, &capturedSpecName, nil)

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	// old count 3 -> new count 5 on be_spec, Type should be BE
	applySpecUpdate(t, res, "be_spec", "S_4_16_P", "S_4_16_P", 3, 5, nil)

	assert.True(t, scaleOutCalled)
	assert.False(t, reduceCalled)
	assert.False(t, scaleUpCalled)
	assert.Equal(t, cdwdoris.SCALE_TYPE_CORE, capturedType)
	assert.Equal(t, uint64(5), capturedNodeCount)
}

func TestAccCdwdorisInstance_ScaleInFeSpecWithDelHosts(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string
	var capturedDelHosts []*string

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, &capturedDelHosts, &capturedType, &capturedNodeCount, &capturedSpecName, nil)

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	// old count 5 -> new count 3, del_hosts specified, ReduceInstance uses them directly
	applySpecUpdate(t, res, "fe_spec", "S_4_16_P", "S_4_16_P", 5, 3, []string{"10.0.0.1", "10.0.0.2"})

	assert.True(t, reduceCalled)
	assert.False(t, scaleOutCalled)
	assert.False(t, scaleUpCalled)
	assert.Equal(t, cdwdoris.SCALE_TYPE_MASTER, capturedType)
	assert.Len(t, capturedDelHosts, 2)
	assert.Equal(t, "10.0.0.1", *capturedDelHosts[0])
	assert.Equal(t, "10.0.0.2", *capturedDelHosts[1])
}

func TestAccCdwdorisInstance_ScaleInBeSpecAutoDelHosts(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string
	var capturedDelHosts []*string

	nodes := make([]*cdwdorisv20211228.InstanceNode, 0, 5)
	for i := 1; i <= 5; i++ {
		nodes = append(nodes, &cdwdorisv20211228.InstanceNode{
			Ip: ptrStringCdwdoris(fmt.Sprintf("10.0.0.%d", i)),
		})
	}

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, &capturedDelHosts, &capturedType, &capturedNodeCount, &capturedSpecName, nodes)

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	// old count 5 -> new count 3, no del_hosts: auto fetch node IPs and remove the last 2
	applySpecUpdate(t, res, "be_spec", "S_4_16_P", "S_4_16_P", 5, 3, nil)

	assert.True(t, reduceCalled)
	assert.False(t, scaleOutCalled)
	assert.False(t, scaleUpCalled)
	assert.Equal(t, cdwdoris.SCALE_TYPE_CORE, capturedType)
	assert.Len(t, capturedDelHosts, 2)
}

func TestAccCdwdorisInstance_ScaleInFeSpecFallbackLastHost(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string
	var capturedDelHosts []*string

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, &capturedDelHosts, &capturedType, &capturedNodeCount, &capturedSpecName, nil)

	// The role filtered query matches no node, the fallback one returns every
	// existing node, so the last ip is removed.
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceNodesByFilter",
		func(_ context.Context, param map[string]interface{}) ([]*cdwdorisv20211228.InstanceNode, []*string, error) {
			if _, ok := param["NodeRole"]; ok {
				return nil, nil, nil
			}
			return []*cdwdorisv20211228.InstanceNode{
				{Ip: ptrStringCdwdoris("10.0.0.1")},
				{Ip: ptrStringCdwdoris("10.0.0.2")},
				{Ip: ptrStringCdwdoris("10.0.0.3")},
			}, nil, nil
		})

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	// old count 5 -> new count 4 without del_hosts: the last existing ip is used
	applySpecUpdate(t, res, "fe_spec", "S_4_16_P", "S_4_16_P", 5, 4, nil)

	assert.True(t, reduceCalled)
	assert.False(t, scaleOutCalled)
	assert.False(t, scaleUpCalled)
	assert.Equal(t, cdwdoris.SCALE_TYPE_MASTER, capturedType)
	assert.Len(t, capturedDelHosts, 1)
	assert.Equal(t, "10.0.0.3", *capturedDelHosts[0])
}

func TestAccCdwdorisInstance_ReadKeepsDelHosts(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.InstanceInfo, error) {
		return &cdwdorisv20211228.InstanceInfo{
			InstanceId:   ptrStringCdwdoris("cdwdoris-del-hosts-123"),
			InstanceName: ptrStringCdwdoris("tf-example"),
			Version:      ptrStringCdwdoris("2.1"),
			Zone:         ptrStringCdwdoris("ap-guangzhou-6"),
			VpcId:        ptrStringCdwdoris("vpc-test"),
			SubnetId:     ptrStringCdwdoris("subnet-test"),
			HA:           ptrStringCdwdoris("true"),
			HaType:       ptrInt64Cdwdoris(1),
			MasterSummary: &cdwdorisv20211228.NodesSummary{
				Spec:     ptrStringCdwdoris("S_4_16_P"),
				NodeSize: ptrInt64Cdwdoris(3),
				Disk:     ptrInt64Cdwdoris(200),
			},
			CoreSummary: &cdwdorisv20211228.NodesSummary{
				Spec:     ptrStringCdwdoris("S_4_16_P"),
				NodeSize: ptrInt64Cdwdoris(3),
				Disk:     ptrInt64Cdwdoris(200),
			},
		}, nil
	})

	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisWorkloadGroupsById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.DescribeWorkloadGroupResponseParams, error) {
		return &cdwdorisv20211228.DescribeWorkloadGroupResponseParams{
			Status: ptrStringCdwdoris("close"),
		}, nil
	})

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"zone":                  "ap-guangzhou-6",
		"ha_flag":               true,
		"ha_type":               1,
		"case_sensitive":        0,
		"enable_multi_zones":    false,
		"workload_group_status": "close",
		"fe_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
				"del_hosts": []interface{}{"10.0.0.9", "10.0.0.8"},
			},
		},
		"be_spec": []interface{}{
			map[string]interface{}{
				"spec_name": "S_4_16_P",
				"count":     3,
				"disk_size": 200,
				"del_hosts": []interface{}{"10.0.0.7"},
			},
		},
	})
	d.SetId("cdwdoris-del-hosts-123")

	err := res.Read(d, newMockMetaCdwdoris())
	assert.NoError(t, err)
	// the cloud API does not return del_hosts, the value already known by terraform
	// must survive the refresh, otherwise the plan would always show a diff
	assert.Equal(t, 2, d.Get("fe_spec.0.del_hosts.#"))
	assert.Equal(t, 1, d.Get("be_spec.0.del_hosts.#"))
	assert.Equal(t, "10.0.0.9", d.Get("fe_spec.0.del_hosts.0"))
	assert.Equal(t, "10.0.0.7", d.Get("be_spec.0.del_hosts.0"))
}

func TestAccCdwdorisInstance_ModifyDiskSizeError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, nil, &capturedType, &capturedNodeCount, &capturedSpecName, nil)

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	oldState := &terraform.InstanceState{
		ID:         "cdwdoris-spec-123",
		Attributes: specAttrMap("be_spec", "S_4_16_P", 3),
	}
	diff := specDiff("be_spec", "S_4_16_P", "S_4_16_P", 3, 3, nil)
	// disk_size changed only: no API supports it, the update must fail instead of
	// being silently reverted by the following read
	diff.Attributes["be_spec.0.disk_size"] = &terraform.ResourceAttrDiff{Old: "200", New: "400"}
	diff.Meta = specDiffMeta()

	_, diags := res.Apply(context.Background(), oldState, diff, newMockMetaCdwdoris())
	assert.True(t, diags.HasError())
	assert.Contains(t, fmt.Sprintf("%v", diags), "be_spec.0.disk_size")
	assert.False(t, scaleOutCalled)
	assert.False(t, reduceCalled)
	assert.False(t, scaleUpCalled)
}

func TestAccCdwdorisInstance_ModifyFeSpecName(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, nil, &capturedType, &capturedNodeCount, &capturedSpecName, nil)

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	// spec name changed only: ScaleUpInstance called, no scale out / scale in
	applySpecUpdate(t, res, "fe_spec", "S_4_16_P", "S_8_32_P", 3, 3, nil)

	assert.True(t, scaleUpCalled)
	assert.False(t, scaleOutCalled)
	assert.False(t, reduceCalled)
	assert.Equal(t, cdwdoris.SCALE_TYPE_MASTER, capturedType)
	assert.Equal(t, "S_8_32_P", capturedSpecName)
}
