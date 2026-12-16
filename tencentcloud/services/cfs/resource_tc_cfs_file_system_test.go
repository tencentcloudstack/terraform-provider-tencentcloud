package cfs_test

import (
	"context"
	"fmt"
	"log"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	cfs "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cfs/v20190719"

	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	localcfs "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cfs"
	svctag "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tag"
)

func init() {
	// go test -v ./tencentcloud -sweep=ap-guangzhou -sweep-run=tencentcloud_cfs_file_system
	resource.AddTestSweepers("tencentcloud_cfs_file_system", &resource.Sweeper{
		Name: "tencentcloud_cfs_file_system",
		F: func(r string) error {
			logId := tccommon.GetLogId(tccommon.ContextNil)
			ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
			cli, _ := tcacctest.SharedClientForRegion(r)
			client := cli.(tccommon.ProviderMeta).GetAPIV3Conn()

			service := localcfs.NewCfsService(client)

			fsList, err := service.DescribeFileSystem(ctx, "", "", "")
			if err != nil {
				return err
			}

			// add scanning resources
			var resources, nonKeepResources []*tccommon.ResourceInstance
			for _, v := range fsList {
				if !tccommon.CheckResourcePersist(*v.FileSystemId, *v.CreationTime) {
					nonKeepResources = append(nonKeepResources, &tccommon.ResourceInstance{
						Id:   *v.FileSystemId,
						Name: *v.FsName,
					})
				}
				resources = append(resources, &tccommon.ResourceInstance{
					Id:         *v.FileSystemId,
					Name:       *v.FsName,
					CreateTime: *v.CreationTime,
				})
			}
			tccommon.ProcessScanCloudResources(client, resources, nonKeepResources, "CreateCfsFileSystem")

			for i := range fsList {
				item := fsList[i]
				id := *item.FileSystemId
				name := *item.FsName
				created := time.Time{}
				if item.CreationTime != nil {
					if result, err := time.Parse(time.RFC3339, *item.CreationTime); err != nil {
						created = result
					}
				}
				if tcacctest.IsResourcePersist(name, &created) {
					continue
				}
				log.Printf("%s -> %s will be sweep", id, name)
				err = service.DeleteFileSystem(ctx, id)
				if err != nil {
					continue
				}
			}

			return nil
		},
	})
}

func TestAccTencentCloudCfsFileSystemResource_Basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { tcacctest.AccPreCheck(t) },
		Providers:    tcacctest.AccProviders,
		CheckDestroy: testAccCheckCfsFileSystemDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCfsFileSystem,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCfsFileSystemExists("tencentcloud_cfs_file_system.foo"),
					resource.TestCheckResourceAttr("tencentcloud_cfs_file_system.foo", "name", "test_cfs_file_system"),
					resource.TestCheckResourceAttr("tencentcloud_cfs_file_system.foo", "availability_zone", "ap-guangzhou-3"),
					resource.TestCheckResourceAttrSet("tencentcloud_cfs_file_system.foo", "access_group_id"),
					resource.TestCheckResourceAttr("tencentcloud_cfs_file_system.foo", "protocol", "NFS"),
				),
			},
			// add tag
			{
				Config: testAccCfsMasterInstance_multiTags("master"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCfsFileSystemExists("tencentcloud_cfs_file_system.foo"),
					resource.TestCheckResourceAttr("tencentcloud_cfs_file_system.foo", "tags.role", "master"),
				),
			},
			// update tag
			{
				Config: testAccCfsMasterInstance_multiTags("master-version2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCfsFileSystemExists("tencentcloud_cfs_file_system.foo"),
					resource.TestCheckResourceAttr("tencentcloud_cfs_file_system.foo", "tags.role", "master-version2"),
				),
			},
			// remove tag
			{
				Config: testAccCfsFileSystem,
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCfsFileSystemExists("tencentcloud_cfs_file_system.foo"),
					resource.TestCheckNoResourceAttr("tencentcloud_cfs_file_system.foo", "tags.role"),
				),
			},
		},
	})
}

func TestAccTencentCloudCfsFileSystemResource_Encrypted(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { tcacctest.AccPreCheck(t) },
		Providers:    tcacctest.AccProviders,
		CheckDestroy: testAccCheckCfsFileSystemDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCfsFileSystemEncrypted,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCfsFileSystemExists("tencentcloud_cfs_file_system.foo"),
					resource.TestCheckResourceAttr("tencentcloud_cfs_file_system.foo", "encrypted", "true"),
				),
			},
		},
	})
}

func TestAccTencentCloudCfsFileSystemResource_KmsKeyId(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { tcacctest.AccPreCheck(t) },
		Providers:    tcacctest.AccProviders,
		CheckDestroy: testAccCheckCfsFileSystemDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCfsFileSystemKmsKeyId,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCfsFileSystemExists("tencentcloud_cfs_file_system.foo"),
					resource.TestCheckResourceAttr("tencentcloud_cfs_file_system.foo", "encrypted", "true"),
					resource.TestCheckResourceAttrSet("tencentcloud_cfs_file_system.foo", "kms_key_id"),
				),
			},
		},
	})
}

func TestAccTencentCloudCfsFileSystemResource_KmsKeyIdEmpty(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { tcacctest.AccPreCheck(t) },
		Providers:    tcacctest.AccProviders,
		CheckDestroy: testAccCheckCfsFileSystemDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCfsFileSystem,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCfsFileSystemExists("tencentcloud_cfs_file_system.foo"),
					resource.TestCheckResourceAttr("tencentcloud_cfs_file_system.foo", "encrypted", "false"),
					resource.TestCheckResourceAttr("tencentcloud_cfs_file_system.foo", "kms_key_id", ""),
				),
			},
		},
	})
}

type mockMetaCfsFileSystem struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaCfsFileSystem) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaCfsFileSystem{}

func newMockMetaCfsFileSystem() *mockMetaCfsFileSystem {
	return &mockMetaCfsFileSystem{client: &connectivity.TencentCloudClient{}}
}

func ptrStringCfsFS(s string) *string { return &s }

func TestCfsFileSystem_NewFields_Schema(t *testing.T) {
	res := localcfs.ResourceTencentCloudCfsFileSystem()
	assert.NotNil(t, res)
	assert.Contains(t, res.Schema, "snapshot_id")
	assert.Contains(t, res.Schema, "auto_snapshot_policy_id")
	assert.Contains(t, res.Schema, "enable_auto_scale_up")
	assert.Contains(t, res.Schema, "cfs_version")
	assert.Contains(t, res.Schema, "meta_type")
	assert.Contains(t, res.Schema, "scenario")
	for _, key := range []string{"snapshot_id", "auto_snapshot_policy_id", "cfs_version", "meta_type", "scenario"} {
		field := res.Schema[key]
		assert.Equal(t, schema.TypeString, field.Type)
		assert.True(t, field.Optional)
		assert.True(t, field.ForceNew)
		assert.Nil(t, field.ValidateFunc)
		assert.NotEmpty(t, field.Description)
	}
	enableAutoScaleUp := res.Schema["enable_auto_scale_up"]
	assert.Equal(t, schema.TypeBool, enableAutoScaleUp.Type)
	assert.True(t, enableAutoScaleUp.Optional)
	assert.True(t, enableAutoScaleUp.ForceNew)
	assert.NotEmpty(t, enableAutoScaleUp.Description)
}

func TestCfsFileSystem_NewFields_Create(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	cfsClient := &cfs.Client{}
	patches.ApplyMethodReturn(newMockMetaCfsFileSystem().client, "UseCfsClient", cfsClient)

	var capturedRequest *cfs.CreateCfsFileSystemRequest
	patches.ApplyMethodFunc(cfsClient, "CreateCfsFileSystem", func(request *cfs.CreateCfsFileSystemRequest) (*cfs.CreateCfsFileSystemResponse, error) {
		capturedRequest = request
		resp := cfs.NewCreateCfsFileSystemResponse()
		resp.Response = &cfs.CreateCfsFileSystemResponseParams{
			FileSystemId: ptrStringCfsFS("cfs-new-fields"),
			RequestId:    ptrStringCfsFS("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(cfsClient, "DescribeCfsFileSystems", func(request *cfs.DescribeCfsFileSystemsRequest) (*cfs.DescribeCfsFileSystemsResponse, error) {
		resp := cfs.NewDescribeCfsFileSystemsResponse()
		resp.Response = &cfs.DescribeCfsFileSystemsResponseParams{
			FileSystems: []*cfs.FileSystemInfo{
				{
					FileSystemId:         ptrStringCfsFS("cfs-new-fields"),
					FsName:               ptrStringCfsFS("tf-test"),
					Zone:                 ptrStringCfsFS("ap-guangzhou-3"),
					Protocol:             ptrStringCfsFS("NFS"),
					StorageType:          ptrStringCfsFS("SD"),
					LifeCycleState:       ptrStringCfsFS("available"),
					CreationTime:         ptrStringCfsFS("2024-01-01 00:00:00"),
					PGroup:               &cfs.PGroup{PGroupId: ptrStringCfsFS("pgroup-basic")},
					AutoSnapshotPolicyId: ptrStringCfsFS("asp-abc123"),
					Version:              ptrStringCfsFS("v3.1"),
					MetaType:             ptrStringCfsFS("basic"),
					Scenario:             ptrStringCfsFS("AgentSandbox"),
				},
			},
			RequestId: ptrStringCfsFS("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(cfsClient, "DescribeMountTargets", func(request *cfs.DescribeMountTargetsRequest) (*cfs.DescribeMountTargetsResponse, error) {
		resp := cfs.NewDescribeMountTargetsResponse()
		resp.Response = &cfs.DescribeMountTargetsResponseParams{
			MountTargets: []*cfs.MountInfo{},
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(&svctag.TagService{}, "DescribeResourceTags", func(_ context.Context, _, _, _, _ string) (map[string]string, error) {
		return map[string]string{}, nil
	})

	meta := newMockMetaCfsFileSystem()
	res := localcfs.ResourceTencentCloudCfsFileSystem()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"availability_zone":       "ap-guangzhou-3",
		"access_group_id":         "pgroup-basic",
		"snapshot_id":             "snapcfs-abc1234",
		"auto_snapshot_policy_id": "asp-abc123",
		"enable_auto_scale_up":    true,
		"cfs_version":             "v3.1",
		"meta_type":               "basic",
		"scenario":                "AgentSandbox",
	})

	err := res.Create(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "cfs-new-fields", d.Id())
	assert.NotNil(t, capturedRequest)
	assert.NotNil(t, capturedRequest.SnapshotId)
	assert.Equal(t, "snapcfs-abc1234", *capturedRequest.SnapshotId)
	assert.NotNil(t, capturedRequest.AutoSnapshotPolicyId)
	assert.Equal(t, "asp-abc123", *capturedRequest.AutoSnapshotPolicyId)
	assert.NotNil(t, capturedRequest.EnableAutoScaleUp)
	assert.Equal(t, true, *capturedRequest.EnableAutoScaleUp)
	assert.NotNil(t, capturedRequest.CfsVersion)
	assert.Equal(t, "v3.1", *capturedRequest.CfsVersion)
	assert.NotNil(t, capturedRequest.MetaType)
	assert.Equal(t, "basic", *capturedRequest.MetaType)
	assert.NotNil(t, capturedRequest.Scenario)
	assert.Equal(t, "AgentSandbox", *capturedRequest.Scenario)
	assert.Equal(t, "asp-abc123", d.Get("auto_snapshot_policy_id").(string))
	assert.Equal(t, "v3.1", d.Get("cfs_version").(string))
	assert.Equal(t, "basic", d.Get("meta_type").(string))
	assert.Equal(t, "AgentSandbox", d.Get("scenario").(string))
}

func TestCfsFileSystem_NewFields_Read(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	cfsClient := &cfs.Client{}
	patches.ApplyMethodReturn(newMockMetaCfsFileSystem().client, "UseCfsClient", cfsClient)

	patches.ApplyMethodFunc(cfsClient, "DescribeCfsFileSystems", func(request *cfs.DescribeCfsFileSystemsRequest) (*cfs.DescribeCfsFileSystemsResponse, error) {
		resp := cfs.NewDescribeCfsFileSystemsResponse()
		resp.Response = &cfs.DescribeCfsFileSystemsResponseParams{
			FileSystems: []*cfs.FileSystemInfo{
				{
					FileSystemId:         ptrStringCfsFS("cfs-new-fields"),
					FsName:               ptrStringCfsFS("tf-test"),
					Zone:                 ptrStringCfsFS("ap-guangzhou-3"),
					Protocol:             ptrStringCfsFS("NFS"),
					StorageType:          ptrStringCfsFS("SD"),
					LifeCycleState:       ptrStringCfsFS("available"),
					CreationTime:         ptrStringCfsFS("2024-01-01 00:00:00"),
					PGroup:               &cfs.PGroup{PGroupId: ptrStringCfsFS("pgroup-basic")},
					AutoSnapshotPolicyId: ptrStringCfsFS("asp-abc123"),
					Version:              ptrStringCfsFS("v3.1"),
					MetaType:             ptrStringCfsFS("basic"),
					Scenario:             ptrStringCfsFS("AgentSandbox"),
				},
			},
			RequestId: ptrStringCfsFS("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(cfsClient, "DescribeMountTargets", func(request *cfs.DescribeMountTargetsRequest) (*cfs.DescribeMountTargetsResponse, error) {
		resp := cfs.NewDescribeMountTargetsResponse()
		resp.Response = &cfs.DescribeMountTargetsResponseParams{
			MountTargets: []*cfs.MountInfo{},
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(&svctag.TagService{}, "DescribeResourceTags", func(_ context.Context, _, _, _, _ string) (map[string]string, error) {
		return map[string]string{}, nil
	})

	meta := newMockMetaCfsFileSystem()
	res := localcfs.ResourceTencentCloudCfsFileSystem()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
	d.SetId("cfs-new-fields")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "asp-abc123", d.Get("auto_snapshot_policy_id").(string))
	assert.Equal(t, "v3.1", d.Get("cfs_version").(string))
	assert.Equal(t, "basic", d.Get("meta_type").(string))
	assert.Equal(t, "AgentSandbox", d.Get("scenario").(string))
}

func TestCfsFileSystem_NewFields_Read_Nil(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	cfsClient := &cfs.Client{}
	patches.ApplyMethodReturn(newMockMetaCfsFileSystem().client, "UseCfsClient", cfsClient)

	patches.ApplyMethodFunc(cfsClient, "DescribeCfsFileSystems", func(request *cfs.DescribeCfsFileSystemsRequest) (*cfs.DescribeCfsFileSystemsResponse, error) {
		resp := cfs.NewDescribeCfsFileSystemsResponse()
		resp.Response = &cfs.DescribeCfsFileSystemsResponseParams{
			FileSystems: []*cfs.FileSystemInfo{
				{
					FileSystemId:   ptrStringCfsFS("cfs-new-fields-nil"),
					FsName:         ptrStringCfsFS("tf-test"),
					Zone:           ptrStringCfsFS("ap-guangzhou-3"),
					Protocol:       ptrStringCfsFS("NFS"),
					StorageType:    ptrStringCfsFS("SD"),
					LifeCycleState: ptrStringCfsFS("available"),
					CreationTime:   ptrStringCfsFS("2024-01-01 00:00:00"),
					PGroup:         &cfs.PGroup{PGroupId: ptrStringCfsFS("pgroup-basic")},
				},
			},
			RequestId: ptrStringCfsFS("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(cfsClient, "DescribeMountTargets", func(request *cfs.DescribeMountTargetsRequest) (*cfs.DescribeMountTargetsResponse, error) {
		resp := cfs.NewDescribeMountTargetsResponse()
		resp.Response = &cfs.DescribeMountTargetsResponseParams{
			MountTargets: []*cfs.MountInfo{},
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(&svctag.TagService{}, "DescribeResourceTags", func(_ context.Context, _, _, _, _ string) (map[string]string, error) {
		return map[string]string{}, nil
	})

	meta := newMockMetaCfsFileSystem()
	res := localcfs.ResourceTencentCloudCfsFileSystem()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
	d.SetId("cfs-new-fields-nil")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "", d.Get("auto_snapshot_policy_id").(string))
	assert.Equal(t, "", d.Get("cfs_version").(string))
	assert.Equal(t, "", d.Get("meta_type").(string))
	assert.Equal(t, "", d.Get("scenario").(string))
}

func TestCfsFileSystem_NewFields_Read_EmptyResponse(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	cfsClient := &cfs.Client{}
	patches.ApplyMethodReturn(newMockMetaCfsFileSystem().client, "UseCfsClient", cfsClient)

	patches.ApplyMethodFunc(cfsClient, "DescribeCfsFileSystems", func(request *cfs.DescribeCfsFileSystemsRequest) (*cfs.DescribeCfsFileSystemsResponse, error) {
		resp := cfs.NewDescribeCfsFileSystemsResponse()
		resp.Response = &cfs.DescribeCfsFileSystemsResponseParams{
			FileSystems: []*cfs.FileSystemInfo{},
			RequestId:   ptrStringCfsFS("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaCfsFileSystem()
	res := localcfs.ResourceTencentCloudCfsFileSystem()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
	d.SetId("cfs-new-fields-nil")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "", d.Id())
}

func testAccCheckCfsFileSystemDestroy(s *terraform.State) error {
	logId := tccommon.GetLogId(tccommon.ContextNil)
	ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
	cfsService := localcfs.NewCfsService(tcacctest.AccProvider.Meta().(tccommon.ProviderMeta).GetAPIV3Conn())
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "tencentcloud_cfs_file_system" {
			continue
		}

		fileSystems, err := cfsService.DescribeFileSystem(ctx, rs.Primary.ID, "", "")
		if err != nil {
			err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
				fileSystems, err = cfsService.DescribeFileSystem(ctx, rs.Primary.ID, "", "")
				if err != nil {
					return tccommon.RetryError(err)
				}
				return nil
			})
		}
		if err != nil {
			return err
		}
		if len(fileSystems) > 0 {
			return fmt.Errorf("cfs file system still exist: %s", rs.Primary.ID)
		}
	}
	return nil
}

func testAccCheckCfsFileSystemExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		logId := tccommon.GetLogId(tccommon.ContextNil)
		ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)

		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("cfs file system %s is not found", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("cfs file system id is not set")
		}
		cfsService := localcfs.NewCfsService(tcacctest.AccProvider.Meta().(tccommon.ProviderMeta).GetAPIV3Conn())
		fileSystems, err := cfsService.DescribeFileSystem(ctx, rs.Primary.ID, "", "")
		if err != nil {
			err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
				fileSystems, err = cfsService.DescribeFileSystem(ctx, rs.Primary.ID, "", "")
				if err != nil {
					return tccommon.RetryError(err)
				}
				return nil
			})
		}
		if err != nil {
			return err
		}
		if len(fileSystems) < 1 {
			return fmt.Errorf("cfs file system is not found")
		}
		return nil
	}
}

const testAccCfsFileSystem = DefaultCfsAccessGroup + `
resource "tencentcloud_vpc" "vpc" {
  name       = "test-cfs-vpc"
  cidr_block = "10.2.0.0/16"
}

resource "tencentcloud_subnet" "subnet" {
  vpc_id            = tencentcloud_vpc.vpc.id
  name              = "test-cfs-subnet"
  cidr_block        = "10.2.11.0/24"
  availability_zone = "ap-guangzhou-3"
}

resource "tencentcloud_cfs_file_system" "foo" {
  name = "test_cfs_file_system"
  availability_zone = "ap-guangzhou-3"
  access_group_id = local.cfs_access_group_id
  protocol = "NFS"
  vpc_id = tencentcloud_vpc.vpc.id
  subnet_id = tencentcloud_subnet.subnet.id
  storage_type = "SD"
}
`

const testAccCfsFileSystemEncrypted = DefaultCfsAccessGroup + `
resource "tencentcloud_vpc" "vpc" {
  name       = "test-cfs-vpc-encrypted"
  cidr_block = "10.2.0.0/16"
}

resource "tencentcloud_subnet" "subnet" {
  vpc_id            = tencentcloud_vpc.vpc.id
  name              = "test-cfs-subnet-encrypted"
  cidr_block        = "10.2.11.0/24"
  availability_zone = "ap-guangzhou-3"
}

resource "tencentcloud_cfs_file_system" "foo" {
  name = "test_cfs_file_system_encrypted"
  availability_zone = "ap-guangzhou-3"
  access_group_id = local.cfs_access_group_id
  protocol = "NFS"
  vpc_id = tencentcloud_vpc.vpc.id
  subnet_id = tencentcloud_subnet.subnet.id
  storage_type = "SD"
  encrypted = true
}
`

const testAccCfsFileSystemKmsKeyId = DefaultCfsAccessGroup + `
resource "tencentcloud_vpc" "vpc" {
  name       = "test-cfs-vpc-kms"
  cidr_block = "10.2.0.0/16"
}

resource "tencentcloud_subnet" "subnet" {
  vpc_id            = tencentcloud_vpc.vpc.id
  name              = "test-cfs-subnet-kms"
  cidr_block        = "10.2.11.0/24"
  availability_zone = "ap-guangzhou-3"
}

resource "tencentcloud_kms_key" "foo" {
  alias = "test-cfs-kms-key"
  description = "key for cfs encryption test"
}

resource "tencentcloud_cfs_file_system" "foo" {
  name = "test_cfs_file_system_kms"
  availability_zone = "ap-guangzhou-3"
  access_group_id = local.cfs_access_group_id
  protocol = "NFS"
  vpc_id = tencentcloud_vpc.vpc.id
  subnet_id = tencentcloud_subnet.subnet.id
  storage_type = "SD"
  encrypted = true
  kms_key_id = tencentcloud_kms_key.foo.id
}
`

func testAccCfsMasterInstance_multiTags(value string) string {
	return fmt.Sprintf(
		`
%s
resource "tencentcloud_vpc" "vpc" {
  name       = "test-cfs-vpc"
  cidr_block = "10.2.0.0/16"
}

resource "tencentcloud_subnet" "subnet" {
  vpc_id            = tencentcloud_vpc.vpc.id
  name              = "test-cfs-subnet"
  cidr_block        = "10.2.11.0/24"
  availability_zone = "ap-guangzhou-3"
}


resource "tencentcloud_cfs_file_system" "foo" {
  name = "test_cfs_file_system"
  availability_zone = "ap-guangzhou-3"
  access_group_id = local.cfs_access_group_id
  protocol = "NFS"
  vpc_id = tencentcloud_vpc.vpc.id
  subnet_id = tencentcloud_subnet.subnet.id
  storage_type = "SD"
  
  tags = {
	  test = "test-tf"
	  role = "%s"
  }
}
`, DefaultCfsAccessGroup, value)
}
