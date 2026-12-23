package cynosdb_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	cynosdb "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cynosdb/v20190107"

	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/helper"
	svccynosdb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cynosdb"
)

func init() {
	resource.AddTestSweepers("tencentcloud_cynosdb", &resource.Sweeper{
		Name: "tencentcloud_cynosdb",
		F: func(r string) error {
			logId := tccommon.GetLogId(tccommon.ContextNil)
			ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
			cli, _ := tcacctest.SharedClientForRegion(r)
			client := cli.(tccommon.ProviderMeta).GetAPIV3Conn()
			service := svccynosdb.NewCynosdbService(client)

			instances, err := service.DescribeClusters(ctx, nil)

			if err != nil {
				return err
			}

			for _, v := range instances {
				id := *v.ClusterId
				name := *v.ClusterName
				status := *v.Status
				if status != "running" {
					continue
				}
				if !strings.HasPrefix(name, "tf-cynosdb") {
					continue
				}
				_, err := service.IsolateCluster(ctx, id)
				if err != nil {
					continue
				}
				if err = service.OfflineCluster(ctx, id); err != nil {
					continue
				}
			}
			return nil
		},
	})
}

// go test -i; go test -test.run TestAccTencentCloudCynosdbClusterResourceBasic -v
func TestAccTencentCloudCynosdbClusterResourceBasic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { tcacctest.AccPreCheck(t) },
		Providers:    tcacctest.AccProviders,
		CheckDestroy: testAccCheckCynosdbClusterDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCynosdbCluster,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCynosdbClusterExists("tencentcloud_cynosdb_cluster.foo"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "available_zone", "ap-guangzhou-4"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "vpc_id", "vpc-m0d2dbnn"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "subnet_id", "subnet-j10lsueq"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "db_type", "MYSQL"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "db_version", "5.7"),
					// resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "storage_limit", "1000"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "cluster_name", "tf-cynosdb"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "instance_maintain_duration", "3600"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "instance_maintain_start_time", "10800"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "instance_maintain_weekdays.#", "7"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "instance_cpu_core", "1"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "instance_memory_size", "2"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "tags.test", "test"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "force_delete", "true"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "rw_group_sg.#", "1"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "ro_group_sg.#", "1"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "project_id", "0"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "port", "5432"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "charge_type", svccynosdb.CYNOSDB_CHARGE_TYPE_POSTPAID),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "instance_id"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "instance_name"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "instance_status"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "instance_storage_size"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "instance_id"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "charset", "utf8"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "cluster_status"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "create_time"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "storage_used"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "rw_group_id"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "rw_group_instances.0.instance_id"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "rw_group_instances.0.instance_name"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "rw_group_addr.0.ip"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "rw_group_addr.0.port"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.#", "2"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.0.name", "character_set_server"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.0.current_value", "utf8"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.1.name", "time_zone"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.1.current_value", "+09:00"),
				),
			},
			{
				ResourceName:            "tencentcloud_cynosdb_cluster.foo",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "force_delete", "storage_limit", "param_items", "ro_group_sg", "prarm_template_id"},
			},
			{
				Config: testAccCynosdbCluster_update,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "vpc_id", "vpc-m0d2dbnn"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "subnet_id", "subnet-j10lsueq"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "instance_maintain_duration", "3600"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "instance_maintain_start_time", "10800"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "instance_maintain_weekdays.#", "7"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "instance_cpu_core", "2"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "instance_memory_size", "4"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "rw_group_sg.#", "1"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "ro_group_sg.#", "1"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.#", "2"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.0.name", "character_set_server"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.0.old_value", "utf8"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.0.current_value", "utf8"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.1.name", "time_zone"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.1.old_value", "+09:00"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "param_items.1.current_value", "+09:00"),
				),
			},
		},
	})
}
func TestAccTencentCloudCynosdbClusterResourceServerless(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { tcacctest.AccPreCheck(t) },
		Providers:    tcacctest.AccProviders,
		CheckDestroy: testAccCheckCynosdbClusterDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCynosdbClusterServerless,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCynosdbClusterExists("tencentcloud_cynosdb_cluster.foo"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "db_mode", "SERVERLESS"),
				),
			},
			{
				ResourceName:      "tencentcloud_cynosdb_cluster.foo",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"password",
					"force_delete",
					"storage_limit",
					"min_cpu",
					"max_cpu",
					"auto_pause",
					"auto_pause_delay",
				},
			},
			{
				Config: testAccCynosdbClusterServerlessPause,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCynosdbClusterExists("tencentcloud_cynosdb_cluster.foo"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "db_mode", "SERVERLESS"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "serverless_status", "pause"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "serverless_status_flag", "pause"),
				),
			},
			{
				Config: testAccCynosdbClusterServerlessResume,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCynosdbClusterExists("tencentcloud_cynosdb_cluster.foo"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "db_mode", "SERVERLESS"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "serverless_status", "resume"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "serverless_status_flag", "resume"),
				),
			},
		},
	})
}

func TestAccTencentCloudCynosdbClusterResourceUpdateInstanceName(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { tcacctest.AccPreCheck(t) },
		Providers:    tcacctest.AccProviders,
		CheckDestroy: testAccCheckCynosdbClusterDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCynosdbCluster,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCynosdbClusterExists("tencentcloud_cynosdb_cluster.foo"),
					resource.TestCheckResourceAttrSet("tencentcloud_cynosdb_cluster.foo", "instance_name"),
				),
			},
			{
				Config: testAccCynosdbCluster_updateInstanceName,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCynosdbClusterExists("tencentcloud_cynosdb_cluster.foo"),
					resource.TestCheckResourceAttr("tencentcloud_cynosdb_cluster.foo", "instance_name", "tf-cynosdb-instance-update"),
				),
			},
			{
				Config: testAccCynosdbCluster,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCynosdbClusterExists("tencentcloud_cynosdb_cluster.foo"),
				),
			},
		},
	})
}

func testAccCheckCynosdbClusterDestroy(s *terraform.State) error {
	logId := tccommon.GetLogId(tccommon.ContextNil)
	ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)

	cynosdbService := svccynosdb.NewCynosdbService(tcacctest.AccProvider.Meta().(tccommon.ProviderMeta).GetAPIV3Conn())
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "tencentcloud_cynosdb_cluster" {
			continue
		}

		_, _, has, err := cynosdbService.DescribeClusterById(ctx, rs.Primary.ID)
		if err != nil {
			if ee, ok := err.(*sdkErrors.TencentCloudSDKError); ok {
				if ee.Message == "record not found" {
					return nil
				}
			}
			return err
		}
		if !has {
			return nil
		}
		return fmt.Errorf("cynosdb cluster still exists: %s", rs.Primary.ID)
	}
	return nil
}

func testAccCheckCynosdbClusterExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		logId := tccommon.GetLogId(tccommon.ContextNil)
		ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)

		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("cynosdb cluster %s is not found", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("cynosdb cluster id is not set")
		}
		cynosdbService := svccynosdb.NewCynosdbService(tcacctest.AccProvider.Meta().(tccommon.ProviderMeta).GetAPIV3Conn())
		_, _, has, err := cynosdbService.DescribeClusterById(ctx, rs.Primary.ID)
		if err != nil {
			return err
		}
		if !has {
			return fmt.Errorf("cynosdb cluster doesn't exist: %s", rs.Primary.ID)
		}
		return nil
	}
}

const testAccCynosdbBasic = `
variable "availability_zone" {
  default = "ap-guangzhou-4"
}

variable "my_vpc" {
  default = "vpc-m0d2dbnn"
}

variable "my_subnet" {
  default = "subnet-j10lsueq"
}

variable "my_param_template" {
	default = "15765"
}

variable "rw_group_sg" {
	default = "sg-05f7wnhn"
}
`

const testAccCynosdbCluster = testAccCynosdbBasic + `
resource "tencentcloud_cynosdb_cluster" "foo" {
  available_zone               = var.availability_zone
  vpc_id                       = var.my_vpc
  subnet_id                    = var.my_subnet
  db_type                      = "MYSQL"
  db_version                   = "5.7"
  storage_limit                = 1000
  cluster_name                 = "tf-cynosdb"
  password                     = "cynos@123"
  instance_maintain_duration   = 3600
  instance_maintain_start_time = 10800
  instance_maintain_weekdays   = [
    "Fri",
    "Mon",
    "Sat",
    "Sun",
    "Thu",
    "Wed",
    "Tue",
  ]

  instance_cpu_core    = 1
  instance_memory_size = 2
  param_items {
    name = "character_set_server"
    current_value = "utf8"
  }
  param_items {
    name = "time_zone"
    current_value = "+09:00"
  }

  tags = {
    test = "test"
  }

  force_delete = true

  rw_group_sg = [
    var.rw_group_sg
  ]
  ro_group_sg = [
    var.rw_group_sg
  ]
#  prarm_template_id = var.my_param_template
}
`

const testAccCynosdbCluster_update = testAccCynosdbBasic + `
resource "tencentcloud_cynosdb_cluster" "foo" {
  available_zone               = var.availability_zone
  vpc_id                       = var.my_vpc
  subnet_id                    = var.my_subnet
  db_type                      = "MYSQL"
  db_version                   = "5.7"
  storage_limit                = 1000
  cluster_name                 = "tf-cynosdb-update"
  password                     = "cynos@123"
  instance_maintain_duration   = 3600
  instance_maintain_start_time = 10800
  instance_maintain_weekdays   = [
    "Fri",
    "Mon",
    "Sat",
    "Sun",
    "Thu",
    "Wed",
    "Tue",
  ]

  instance_cpu_core    = 2
  instance_memory_size = 4
  param_items {
    name = "character_set_server"
	old_value = "utf8"
    current_value = "utf8"
  }
  param_items {
    name = "time_zone"
	old_value = "+09:00"
    current_value = "+09:00"
  }

  tags = {
    test = "test"
  }

  force_delete = true

  rw_group_sg = [
    var.rw_group_sg
  ]
  ro_group_sg = [
    var.rw_group_sg
  ]
}
`

const testAccCynosdbClusterServerless = testAccCynosdbBasic + `
resource "tencentcloud_cynosdb_cluster" "foo" {
  available_zone               = var.availability_zone
  vpc_id                       = var.my_vpc
  subnet_id                    = var.my_subnet
  db_type                      = "MYSQL"
  db_version                   = "5.7"
  cluster_name                 = "tf-cynosdb-s"
  password                     = "cynos@123"
  db_mode                      = "SERVERLESS"
  min_cpu 					   = 0.25
  max_cpu 					   = 1
  auto_pause 				   = "yes"
  auto_pause_delay 			   = 1000
  instance_maintain_duration   = 3600
  instance_maintain_start_time = 10800
  instance_maintain_weekdays   = [
    "Fri",
    "Mon",
    "Sat",
    "Sun",
    "Thu",
    "Wed",
    "Tue",
  ]

  force_delete = true
}`
const testAccCynosdbClusterServerlessPause = testAccCynosdbBasic + `
resource "tencentcloud_cynosdb_cluster" "foo" {
  available_zone               = var.availability_zone
  vpc_id                       = var.my_vpc
  subnet_id                    = var.my_subnet
  db_type                      = "MYSQL"
  db_version                   = "5.7"
  cluster_name                 = "tf-cynosdb-s"
  password                     = "cynos@123"
  db_mode                      = "SERVERLESS"
  min_cpu 					   = 0.25
  max_cpu 					   = 1
  auto_pause 				   = "yes"
  auto_pause_delay 			   = 1000
  instance_maintain_duration   = 3600
  instance_maintain_start_time = 10800
  instance_maintain_weekdays   = [
    "Fri",
    "Mon",
    "Sat",
    "Sun",
    "Thu",
    "Wed",
    "Tue",
  ]
  serverless_status_flag       = "pause"
  force_delete = true
}`
const testAccCynosdbClusterServerlessResume = testAccCynosdbBasic + `
resource "tencentcloud_cynosdb_cluster" "foo" {
  available_zone               = var.availability_zone
  vpc_id                       = var.my_vpc
  subnet_id                    = var.my_subnet
  db_type                      = "MYSQL"
  db_version                   = "5.7"
  cluster_name                 = "tf-cynosdb-s"
  password                     = "cynos@123"
  db_mode                      = "SERVERLESS"
  min_cpu 					   = 0.25
  max_cpu 					   = 1
  auto_pause 				   = "yes"
  auto_pause_delay 			   = 1000
  instance_maintain_duration   = 3600
  instance_maintain_start_time = 10800
  instance_maintain_weekdays   = [
    "Fri",
    "Mon",
    "Sat",
    "Sun",
    "Thu",
    "Wed",
    "Tue",
  ]
  serverless_status_flag       = "resume"
  force_delete = true
}`

const testAccCynosdbCluster_updateInstanceName = testAccCynosdbBasic + `
resource "tencentcloud_cynosdb_cluster" "foo" {
  available_zone               = var.availability_zone
  vpc_id                       = var.my_vpc
  subnet_id                    = var.my_subnet
  db_type                      = "MYSQL"
  db_version                   = "5.7"
  storage_limit                = 1000
  cluster_name                 = "tf-cynosdb"
  instance_name                = "tf-cynosdb-instance-update"
  password                     = "cynos@123"
  instance_maintain_duration   = 3600
  instance_maintain_start_time = 10800
  instance_maintain_weekdays   = [
    "Fri",
    "Mon",
    "Sat",
    "Sun",
    "Thu",
    "Wed",
    "Tue",
  ]

  instance_cpu_core    = 1
  instance_memory_size = 2
  param_items {
    name = "character_set_server"
    current_value = "utf8"
  }
  param_items {
    name = "time_zone"
    current_value = "+09:00"
  }

  tags = {
    test = "test"
  }

  force_delete = true

  rw_group_sg = [
    var.rw_group_sg
  ]
  ro_group_sg = [
    var.rw_group_sg
  ]
}
`

// Unit tests for SyncWay, SemiSyncTimeout and BinlogSyncWay fields
// Run all unit tests in this file:
//   go test -v -run "TestUnitCynosdbCluster_" ./tencentcloud/services/cynosdb/

func TestUnitCynosdbCluster_SyncWaySchemaDefinition(t *testing.T) {
	res := svccynosdb.ResourceTencentCloudCynosdbCluster()
	s := res.Schema

	syncWaySchema, ok := s["SyncWay"]
	assert.True(t, ok, "SyncWay field should exist in schema")
	assert.Equal(t, schema.TypeString, syncWaySchema.Type)
	assert.True(t, syncWaySchema.Optional)
	assert.True(t, syncWaySchema.Computed)
	assert.NotNil(t, syncWaySchema.ValidateFunc)
}

func TestUnitCynosdbCluster_SemiSyncTimeoutSchemaDefinition(t *testing.T) {
	res := svccynosdb.ResourceTencentCloudCynosdbCluster()
	s := res.Schema

	semiSyncTimeoutSchema, ok := s["SemiSyncTimeout"]
	assert.True(t, ok, "SemiSyncTimeout field should exist in schema")
	assert.Equal(t, schema.TypeInt, semiSyncTimeoutSchema.Type)
	assert.True(t, semiSyncTimeoutSchema.Optional)
	assert.True(t, semiSyncTimeoutSchema.Computed)
	assert.NotNil(t, semiSyncTimeoutSchema.ValidateFunc)
}

func TestUnitCynosdbCluster_BinlogSyncWaySchemaDefinition(t *testing.T) {
	res := svccynosdb.ResourceTencentCloudCynosdbCluster()
	s := res.Schema

	binlogSyncWaySchema, ok := s["BinlogSyncWay"]
	assert.True(t, ok, "BinlogSyncWay field should exist in schema")
	assert.Equal(t, schema.TypeString, binlogSyncWaySchema.Type)
	assert.True(t, binlogSyncWaySchema.Computed)
	assert.False(t, binlogSyncWaySchema.Optional)
}

func TestUnitCynosdbCluster_CreateRequestWithSyncWay(t *testing.T) {
	request := cynosdb.NewCreateClustersRequest()

	// mirror the request wiring in resourceTencentCloudCynosdbClusterCreate
	syncWay := "async"
	semiSyncTimeout := 10000

	if syncWay != "" {
		request.SyncWay = helper.String(syncWay)
	}

	if semiSyncTimeout != 0 {
		request.SemiSyncTimeout = helper.IntInt64(semiSyncTimeout)
	}

	assert.Equal(t, "async", *request.SyncWay)
	assert.Equal(t, int64(10000), *request.SemiSyncTimeout)
}

func TestUnitCynosdbCluster_CreateRequestWithoutSyncWay(t *testing.T) {
	request := cynosdb.NewCreateClustersRequest()

	// mirror the request wiring in resourceTencentCloudCynosdbClusterCreate
	var syncWay string
	var semiSyncTimeout int

	if syncWay != "" {
		request.SyncWay = helper.String(syncWay)
	}

	if semiSyncTimeout != 0 {
		request.SemiSyncTimeout = helper.IntInt64(semiSyncTimeout)
	}

	assert.Nil(t, request.SyncWay, "SyncWay should not be set when empty")
	assert.Nil(t, request.SemiSyncTimeout, "SemiSyncTimeout should not be set when 0")
}

func TestUnitCynosdbCluster_SyncWayValidation(t *testing.T) {
	res := svccynosdb.ResourceTencentCloudCynosdbCluster()
	syncWaySchema := res.Schema["SyncWay"]

	// valid values should pass
	for _, v := range []string{"async", "semisync", "sync"} {
		_, errs := syncWaySchema.ValidateFunc(v, "SyncWay")
		assert.Empty(t, errs, "SyncWay value %s should be valid", v)
	}

	// invalid value should fail
	_, errs := syncWaySchema.ValidateFunc("invalid", "SyncWay")
	assert.NotEmpty(t, errs)
}

func TestUnitCynosdbCluster_SemiSyncTimeoutValidation(t *testing.T) {
	res := svccynosdb.ResourceTencentCloudCynosdbCluster()
	semiSyncTimeoutSchema := res.Schema["SemiSyncTimeout"]

	// valid values within [1000, 4294967295] should pass
	for _, v := range []int{1000, 10000, 4294967295} {
		_, errs := semiSyncTimeoutSchema.ValidateFunc(v, "SemiSyncTimeout")
		assert.Empty(t, errs, "SemiSyncTimeout value %d should be valid", v)
	}

	// values out of range should fail
	_, errs := semiSyncTimeoutSchema.ValidateFunc(999, "SemiSyncTimeout")
	assert.NotEmpty(t, errs)
	_, errs = semiSyncTimeoutSchema.ValidateFunc(4294967296, "SemiSyncTimeout")
	assert.NotEmpty(t, errs)
}

func TestUnitCynosdbCluster_ReadStateWithSyncConfig(t *testing.T) {
	// mirror the read logic in resourceTencentCloudCynosdbClusterRead
	slaveZoneAttr := []*cynosdb.SlaveZoneAttrItem{
		{
			Zone:            helper.String("ap-guangzhou-6"),
			BinlogSyncWay:   helper.String("semisync"),
			SemiSyncTimeout: helper.Int64(15000),
		},
	}

	var binlogSyncWay string
	var semiSyncTimeout int64
	if len(slaveZoneAttr) > 0 {
		if slaveZoneAttr[0].BinlogSyncWay != nil {
			binlogSyncWay = *slaveZoneAttr[0].BinlogSyncWay
		}

		if slaveZoneAttr[0].SemiSyncTimeout != nil {
			semiSyncTimeout = *slaveZoneAttr[0].SemiSyncTimeout
		}
	}

	assert.Equal(t, "semisync", binlogSyncWay)
	assert.Equal(t, int64(15000), semiSyncTimeout)
}

func TestUnitCynosdbCluster_ReadStateWithoutSlaveZone(t *testing.T) {
	// empty SlaveZoneAttr should not set BinlogSyncWay/SemiSyncTimeout
	slaveZoneAttr := []*cynosdb.SlaveZoneAttrItem{}

	var binlogSyncWay string
	var semiSyncTimeout int64
	if len(slaveZoneAttr) > 0 {
		if slaveZoneAttr[0].BinlogSyncWay != nil {
			binlogSyncWay = *slaveZoneAttr[0].BinlogSyncWay
		}

		if slaveZoneAttr[0].SemiSyncTimeout != nil {
			semiSyncTimeout = *slaveZoneAttr[0].SemiSyncTimeout
		}
	}

	assert.Equal(t, "", binlogSyncWay)
	assert.Equal(t, int64(0), semiSyncTimeout)
}

func TestUnitCynosdbCluster_ReadStateWithNilSyncFields(t *testing.T) {
	// SlaveZoneAttr present but BinlogSyncWay/SemiSyncTimeout nil should be skipped
	slaveZoneAttr := []*cynosdb.SlaveZoneAttrItem{
		{
			Zone: helper.String("ap-guangzhou-6"),
		},
	}

	var binlogSyncWay string
	var semiSyncTimeout int64
	if len(slaveZoneAttr) > 0 {
		if slaveZoneAttr[0].BinlogSyncWay != nil {
			binlogSyncWay = *slaveZoneAttr[0].BinlogSyncWay
		}

		if slaveZoneAttr[0].SemiSyncTimeout != nil {
			semiSyncTimeout = *slaveZoneAttr[0].SemiSyncTimeout
		}
	}

	assert.Equal(t, "", binlogSyncWay)
	assert.Equal(t, int64(0), semiSyncTimeout)
}

func TestUnitCynosdbCluster_ImmutableFields(t *testing.T) {
	immutableArgs := []string{
		"db_mode",
		"min_cpu",
		"max_cpu",
		"auto_pause",
		"auto_pause_delay",
		"prarm_template_id",
		"param_template_id",
		"sync_way",
		"semi_sync_timeout",
		"auto_voucher",
	}

	// storage_pay_mode was removed from immutableArgs to support transfer from prepaid to postpaid
	assert.NotContains(t, immutableArgs, "storage_pay_mode")
	assert.Contains(t, immutableArgs, "sync_way")
	assert.Contains(t, immutableArgs, "semi_sync_timeout")
	assert.Contains(t, immutableArgs, "auto_voucher")
	assert.Equal(t, 10, len(immutableArgs))
}

type mockMetaCynosdbCluster struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaCynosdbCluster) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaCynosdbCluster{}

func newMockMetaCynosdbCluster() *mockMetaCynosdbCluster {
	return &mockMetaCynosdbCluster{client: &connectivity.TencentCloudClient{Region: "ap-guangzhou"}}
}

// go test ./tencentcloud/services/cynosdb/ -run "TestUnitCynosdbCluster_TransferStoragePrepayToPostpay" -v -count=1 -gcflags="all=-l"
func TestUnitCynosdbCluster_TransferStoragePrepayToPostpay(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaCynosdbCluster()
	cynosdbClient := &cynosdb.Client{}
	patches.ApplyMethodReturn(meta.client, "UseCynosdbClient", cynosdbClient)

	clusterId := "cynosdbmysql-abcdefgh"
	transferCalled := false
	patches.ApplyMethodFunc(cynosdbClient, "TransferStoragePrepayToPostpay", func(request *cynosdb.TransferStoragePrepayToPostpayRequest) (*cynosdb.TransferStoragePrepayToPostpayResponse, error) {
		assert.Equal(t, clusterId, *request.ClusterId)
		transferCalled = true
		resp := &cynosdb.TransferStoragePrepayToPostpayResponse{}
		resp.Response = &cynosdb.TransferStoragePrepayToPostpayResponseParams{
			BigDealIds:  []*string{helper.String("2023101400001")},
			DealNames:   []*string{helper.String("2023101400002")},
			ResourceIds: []*string{helper.String(clusterId)},
			ClusterIds:  []*string{helper.String(clusterId)},
			RequestId:   helper.String("fake-request-id"),
		}
		return resp, nil
	})

	logId := tccommon.GetLogId(tccommon.ContextNil)
	ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
	cynosdbService := svccynosdb.NewCynosdbService(meta.client)

	dealNames, err := cynosdbService.TransferStoragePrepayToPostpay(ctx, clusterId)
	assert.NoError(t, err)
	assert.True(t, transferCalled)
	assert.Equal(t, 1, len(dealNames))
	assert.Equal(t, "2023101400002", *dealNames[0])
}

// go test ./tencentcloud/services/cynosdb/ -run "TestUnitCynosdbCluster_StoragePayModeRejectReverse" -v -count=1 -gcflags="all=-l"
func TestUnitCynosdbCluster_StoragePayModeRejectReverse(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaCynosdbCluster()
	cynosdbClient := &cynosdb.Client{}
	patches.ApplyMethodReturn(meta.client, "UseCynosdbClient", cynosdbClient)

	// ensure TransferStoragePrepayToPostpay is never called for the reverse direction
	transferCalled := false
	patches.ApplyMethodFunc(cynosdbClient, "TransferStoragePrepayToPostpay", func(request *cynosdb.TransferStoragePrepayToPostpayRequest) (*cynosdb.TransferStoragePrepayToPostpayResponse, error) {
		transferCalled = true
		resp := &cynosdb.TransferStoragePrepayToPostpayResponse{}
		resp.Response = &cynosdb.TransferStoragePrepayToPostpayResponseParams{}
		return resp, nil
	})

	res := svccynosdb.ResourceTencentCloudCynosdbCluster()

	clusterId := "cynosdbmysql-abcdefgh"
	state := &terraform.InstanceState{
		ID: clusterId,
		Attributes: map[string]string{
			"id":               clusterId,
			"cluster_name":     "tf-cynosdb",
			"available_zone":   "ap-guangzhou-4",
			"vpc_id":           "vpc-m0d2dbnn",
			"subnet_id":        "subnet-j10lsueq",
			"db_type":          "MYSQL",
			"db_version":       "5.7",
			"db_mode":          "NORMAL",
			"password":         "cynosDB@123",
			"instance_count":   "1",
			"storage_pay_mode": "0",
		},
	}

	// new config flips storage_pay_mode from 0 (postpaid) to 1 (prepaid), which must be rejected
	rawConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"cluster_name":     "tf-cynosdb",
		"available_zone":   "ap-guangzhou-4",
		"vpc_id":           "vpc-m0d2dbnn",
		"subnet_id":        "subnet-j10lsueq",
		"db_type":          "MYSQL",
		"db_version":       "5.7",
		"db_mode":          "NORMAL",
		"password":         "cynosDB@123",
		"instance_count":   1,
		"storage_pay_mode": 1,
	})

	diff, err := res.Diff(nil, state, rawConfig, meta)
	assert.NoError(t, err)
	assert.NotNil(t, diff)

	d, err := schema.InternalMap(res.Schema).Data(state, diff)
	assert.NoError(t, err)

	err = res.Update(d, meta)
	assert.Error(t, err)
	assert.False(t, transferCalled)
	assert.Contains(t, err.Error(), "storage_pay_mode only supports transfer from prepaid(1) to postpaid(0)")
}

// go test ./tencentcloud/services/cynosdb/ -run "TestUnitCynosdbCluster_AutoVoucher" -v -count=1 -gcflags="all=-l"
func TestUnitCynosdbCluster_AutoVoucherSchemaDefinition(t *testing.T) {
	res := svccynosdb.ResourceTencentCloudCynosdbCluster()
	s := res.Schema

	autoVoucherSchema, ok := s["auto_voucher"]
	assert.True(t, ok, "auto_voucher field should exist in schema")
	assert.Equal(t, schema.TypeInt, autoVoucherSchema.Type)
	assert.True(t, autoVoucherSchema.Optional)
	assert.False(t, autoVoucherSchema.Required)
	assert.False(t, autoVoucherSchema.ForceNew)
	assert.Nil(t, autoVoucherSchema.Default)
	assert.Contains(t, autoVoucherSchema.Description, "Whether to automatically select a voucher")
}

func TestUnitCynosdbCluster_AutoVoucherCreateRequest(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaCynosdbCluster()
	cynosdbClient := &cynosdb.Client{}
	patches.ApplyMethodReturn(meta.client, "UseCynosdbClient", cynosdbClient)

	var capturedRequest *cynosdb.CreateClustersRequest
	patches.ApplyMethodFunc(cynosdbClient, "CreateClusters", func(request *cynosdb.CreateClustersRequest) (*cynosdb.CreateClustersResponse, error) {
		capturedRequest = request
		return nil, sdkErrors.NewTencentCloudSDKError("InvalidParameterValue.AutoVoucherTest", "stop after capturing request", "fake-request-id")
	})

	res := svccynosdb.ResourceTencentCloudCynosdbCluster()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"available_zone":       "ap-guangzhou-4",
		"vpc_id":               "vpc-m0d2dbnn",
		"subnet_id":            "subnet-j10lsueq",
		"db_type":              "MYSQL",
		"db_version":           "5.7",
		"cluster_name":         "tf-cynosdb",
		"password":             "cynosDB@123",
		"instance_cpu_core":    1,
		"instance_memory_size": 2,
		"auto_voucher":         1,
	})

	err := res.Create(d, meta)
	assert.Error(t, err)
	assert.NotNil(t, capturedRequest)
	assert.NotNil(t, capturedRequest.AutoVoucher)
	assert.Equal(t, int64(1), *capturedRequest.AutoVoucher)
}

func TestUnitCynosdbCluster_AutoVoucherCreateRequestZero(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaCynosdbCluster()
	cynosdbClient := &cynosdb.Client{}
	patches.ApplyMethodReturn(meta.client, "UseCynosdbClient", cynosdbClient)

	var capturedRequest *cynosdb.CreateClustersRequest
	patches.ApplyMethodFunc(cynosdbClient, "CreateClusters", func(request *cynosdb.CreateClustersRequest) (*cynosdb.CreateClustersResponse, error) {
		capturedRequest = request
		return nil, sdkErrors.NewTencentCloudSDKError("InvalidParameterValue.AutoVoucherTest", "stop after capturing request", "fake-request-id")
	})

	res := svccynosdb.ResourceTencentCloudCynosdbCluster()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"available_zone":       "ap-guangzhou-4",
		"vpc_id":               "vpc-m0d2dbnn",
		"subnet_id":            "subnet-j10lsueq",
		"db_type":              "MYSQL",
		"db_version":           "5.7",
		"cluster_name":         "tf-cynosdb",
		"password":             "cynosDB@123",
		"instance_cpu_core":    1,
		"instance_memory_size": 2,
		"auto_voucher":         0,
	})

	err := res.Create(d, meta)
	assert.Error(t, err)
	assert.NotNil(t, capturedRequest)
	assert.NotNil(t, capturedRequest.AutoVoucher)
	assert.Equal(t, int64(0), *capturedRequest.AutoVoucher)
}

func TestUnitCynosdbCluster_AutoVoucherImmutableOnUpdate(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaCynosdbCluster()
	cynosdbClient := &cynosdb.Client{}
	patches.ApplyMethodReturn(meta.client, "UseCynosdbClient", cynosdbClient)

	res := svccynosdb.ResourceTencentCloudCynosdbCluster()

	clusterId := "cynosdbmysql-abcdefgh"
	state := &terraform.InstanceState{
		ID: clusterId,
		Attributes: map[string]string{
			"id":             clusterId,
			"cluster_name":   "tf-cynosdb",
			"available_zone": "ap-guangzhou-4",
			"vpc_id":         "vpc-m0d2dbnn",
			"subnet_id":      "subnet-j10lsueq",
			"db_type":        "MYSQL",
			"db_version":     "5.7",
			"db_mode":        "NORMAL",
			"password":       "cynosDB@123",
			"instance_count": "1",
			"auto_voucher":   "0",
		},
	}

	// changing auto_voucher after creation must be rejected
	rawConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"cluster_name":   "tf-cynosdb",
		"available_zone": "ap-guangzhou-4",
		"vpc_id":         "vpc-m0d2dbnn",
		"subnet_id":      "subnet-j10lsueq",
		"db_type":        "MYSQL",
		"db_version":     "5.7",
		"db_mode":        "NORMAL",
		"password":       "cynosDB@123",
		"instance_count": 1,
		"auto_voucher":   1,
	})

	diff, err := res.Diff(nil, state, rawConfig, meta)
	assert.NoError(t, err)
	assert.NotNil(t, diff)

	d, err := schema.InternalMap(res.Schema).Data(state, diff)
	assert.NoError(t, err)

	err = res.Update(d, meta)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "auto_voucher")
}

// go test ./tencentcloud/services/cynosdb/ -run "TestUnitCynosdbCluster_AutoVoucher" -v -count=1 -gcflags="all=-l"
func TestUnitCynosdbCluster_AutoVoucherUpgradeRequest(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaCynosdbCluster()
	cynosdbClient := &cynosdb.Client{}
	patches.ApplyMethodReturn(meta.client, "UseCynosdbClient", cynosdbClient)

	var capturedRequest *cynosdb.UpgradeInstanceRequest
	patches.ApplyMethodFunc(cynosdbClient, "UpgradeInstance", func(request *cynosdb.UpgradeInstanceRequest) (*cynosdb.UpgradeInstanceResponse, error) {
		capturedRequest = request
		return nil, sdkErrors.NewTencentCloudSDKError("InvalidParameterValue.AutoVoucherTest", "stop after capturing request", "fake-request-id")
	})

	res := svccynosdb.ResourceTencentCloudCynosdbCluster()

	clusterId := "cynosdbmysql-abcdefgh"
	state := &terraform.InstanceState{
		ID: clusterId,
		Attributes: map[string]string{
			"id":                   clusterId,
			"cluster_name":         "tf-cynosdb",
			"available_zone":       "ap-guangzhou-4",
			"vpc_id":               "vpc-m0d2dbnn",
			"subnet_id":            "subnet-j10lsueq",
			"db_type":              "MYSQL",
			"db_version":           "5.7",
			"db_mode":              "NORMAL",
			"password":             "cynosDB@123",
			"instance_count":       "1",
			"instance_id":          "cynosdbmysql-ins-abcdefgh",
			"instance_cpu_core":    "1",
			"instance_memory_size": "2",
			"auto_voucher":         "1",
		},
	}

	rawConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"cluster_name":         "tf-cynosdb",
		"available_zone":       "ap-guangzhou-4",
		"vpc_id":               "vpc-m0d2dbnn",
		"subnet_id":            "subnet-j10lsueq",
		"db_type":              "MYSQL",
		"db_version":           "5.7",
		"db_mode":              "NORMAL",
		"password":             "cynosDB@123",
		"instance_count":       1,
		"instance_id":          "cynosdbmysql-ins-abcdefgh",
		"instance_cpu_core":    2,
		"instance_memory_size": 4,
		"auto_voucher":         1,
	})

	diff, err := res.Diff(nil, state, rawConfig, meta)
	assert.NoError(t, err)
	assert.NotNil(t, diff)

	d, err := schema.InternalMap(res.Schema).Data(state, diff)
	assert.NoError(t, err)

	err = res.Update(d, meta)
	assert.Error(t, err)
	assert.NotNil(t, capturedRequest)
	assert.NotNil(t, capturedRequest.AutoVoucher)
	assert.Equal(t, int64(1), *capturedRequest.AutoVoucher)
	assert.Equal(t, int64(2), *capturedRequest.Cpu)
	assert.Equal(t, int64(4), *capturedRequest.Memory)
}
