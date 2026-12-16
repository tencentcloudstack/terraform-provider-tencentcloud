package cfs

import (
	"context"
	"fmt"
	"log"
	"time"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	svctag "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tag"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	cfs "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cfs/v20190719"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

func ResourceTencentCloudCfsFileSystem() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudCfsFileSystemCreate,
		Read:   resourceTencentCloudCfsFileSystemRead,
		Update: resourceTencentCloudCfsFileSystemUpdate,
		Delete: resourceTencentCloudCfsFileSystemDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(20 * time.Minute),
			Update: schema.DefaultTimeout(20 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Name of a file system.",
			},
			"availability_zone": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The available zone that the file system locates at.",
			},
			"access_group_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "ID of a access group.",
			},
			"net_interface": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      CFS_NET_VPC,
				ValidateFunc: tccommon.ValidateAllowedStringValue(CFS_NET),
				Description:  "Network type, Default `VPC`. Valid values: `VPC` and `CCN`. Select `VPC` for a Standard or High-Performance file system, and `CCN` for a Standard Turbo or High-Performance Turbo one.",
			},
			"protocol": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      CFS_PROTOCOL_NFS,
				ValidateFunc: tccommon.ValidateAllowedStringValue(CFS_PROTOCOL),
				ForceNew:     true,
				Description:  "File system protocol. Valid values: `NFS`, `CIFS`, `TURBO`. If this parameter is left empty, `NFS` is used by default. For the Turbo series, you must set this parameter to `TURBO`.",
			},
			"storage_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      CFS_STORAGETYPE_SD,
				ValidateFunc: tccommon.ValidateAllowedStringValue(CFS_STORAGETYPE),
				ForceNew:     true,
				Description:  "Storage type of the file system. Valid values: `SD` (Standard), `HP` (High-Performance), `TB` (Standard Turbo), and `TP` (High-Performance Turbo). Default value: `SD`.",
			},
			"vpc_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "ID of a VPC network.",
			},
			"subnet_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "ID of a subnet.",
			},
			"mount_ip": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				Description: "IP of mount point.",
			},
			"ccn_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "CCN instance ID (required if the network type is CCN).",
			},
			"cidr_block": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "CCN IP range used by the CFS (required if the network type is CCN), which cannot conflict with other IP ranges bound in CCN.",
			},
			"capacity": {
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				Description: "File system capacity, in GiB (required for the Turbo series). For Standard Turbo, the minimum purchase required is 40,960 GiB (40 TiB) and the expansion increment is 20,480 GiB (20 TiB). For High-Performance Turbo, the minimum purchase required is 20,480 GiB (20 TiB) and the expansion increment is 10,240 GiB (10 TiB).",
			},
			"encrypted": {
				Type:        schema.TypeBool,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				Description: "Indicates whether the cfs_file_system is encrypted. true means encrypted, false means not encrypted. Modifying this parameter will trigger a rebuild.",
			},
			"kms_key_id": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				Description: "ID of the KMS key used for encryption. Required only when a general-purpose file system is encrypted. The general-purpose file system encryption is a whitelist feature and is not supported in all regions. To use it, please submit a ticket for application.",
			},
			"snapshot_id": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "File system snapshot ID For valid values, see DescribeCfsSnapshots.",
			},
			"auto_snapshot_policy_id": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				Description: "Scheduled snapshot policy ID For valid values, see DescribeAutoSnapshotPolicies.",
			},
			"enable_auto_scale_up": {
				Type:        schema.TypeBool,
				Optional:    true,
				ForceNew:    true,
				Description: "Indicates whether to enable the automatic scale-out policy. Only turbo file storage supports this feature.",
			},
			"cfs_version": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				Description: "File system version. Valid values: v1.5: Creates a General Purpose Standard or General Purpose Performance file system.; v3.1: Creates a General Purpose Standard (Enhanced) or General Purpose Performance (Enhanced) file system. This parameter is required if you want to create an enhanced file system.; v4.0: Creates a Turbo Standard, Turbo Performance, or Throughput file system. This parameter is optional. To create a General Purpose Standard (Enhanced) or General Purpose Performance (Enhanced) file system, the root account must be added to the allowlist. Contact us if needed.",
			},
			"meta_type": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				Description: "Metadata type of the Turbo file system. Valid values: basic: Creates standard metadata.; enhanced: Creates enhanced metadata. For details, see Turbo File System Metadata Types.",
			},
			"scenario": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				Description: "Business scenario. Valid values: AgentSandbox: Required when creating AgentCFS.",
			},
			// computed
			"create_time": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Create time of the file system.",
			},
			"fs_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Mount root-directory.",
			},
			"tags": {
				Type:        schema.TypeMap,
				Optional:    true,
				Description: "Instance tags.",
			},
		},
	}
}

func resourceTencentCloudCfsFileSystemCreate(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cfs_file_system.create")()
	logId := tccommon.GetLogId(tccommon.ContextNil)
	ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
	cfsService := CfsService{
		client: meta.(tccommon.ProviderMeta).GetAPIV3Conn(),
	}

	request := cfs.NewCreateCfsFileSystemRequest()
	request.Zone = helper.String(d.Get("availability_zone").(string))
	request.NetInterface = helper.String(d.Get("net_interface").(string))
	request.PGroupId = helper.String(d.Get("access_group_id").(string))
	request.Protocol = helper.String(d.Get("protocol").(string))
	request.VpcId = helper.String(d.Get("vpc_id").(string))
	request.SubnetId = helper.String(d.Get("subnet_id").(string))
	request.StorageType = helper.String(d.Get("storage_type").(string))
	if v, ok := d.GetOk("name"); ok {
		request.FsName = helper.String(v.(string))
	}
	if v, ok := d.GetOk("mount_ip"); ok {
		request.MountIP = helper.String(v.(string))
	}
	if v, ok := d.GetOk("ccn_id"); ok {
		request.CcnId = helper.String(v.(string))
	}
	if v, ok := d.GetOk("cidr_block"); ok {
		request.CidrBlock = helper.String(v.(string))
	}
	if v, ok := d.GetOkExists("capacity"); ok {
		request.Capacity = helper.IntUint64(v.(int))
	}

	if v := helper.GetTags(d, "tags"); len(v) > 0 {
		for tagKey, tagValue := range v {
			tag := cfs.TagInfo{
				TagKey:   helper.String(tagKey),
				TagValue: helper.String(tagValue),
			}
			request.ResourceTags = append(request.ResourceTags, &tag)
		}
	}

	if v, ok := d.GetOkExists("encrypted"); ok {
		request.Encrypted = helper.Bool(v.(bool))
	}

	if v, ok := d.GetOk("kms_key_id"); ok {
		request.KmsKeyId = helper.String(v.(string))
	}

	if v, ok := d.GetOk("snapshot_id"); ok {
		request.SnapshotId = helper.String(v.(string))
	}

	if v, ok := d.GetOk("auto_snapshot_policy_id"); ok {
		request.AutoSnapshotPolicyId = helper.String(v.(string))
	}

	if v, ok := d.GetOkExists("enable_auto_scale_up"); ok {
		request.EnableAutoScaleUp = helper.Bool(v.(bool))
	}

	if v, ok := d.GetOk("cfs_version"); ok {
		request.CfsVersion = helper.String(v.(string))
	}

	if v, ok := d.GetOk("meta_type"); ok {
		request.MetaType = helper.String(v.(string))
	}

	if v, ok := d.GetOk("scenario"); ok {
		request.Scenario = helper.String(v.(string))
	}

	fsId := ""
	err := resource.Retry(3*tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, err := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCfsClient().CreateCfsFileSystem(request)
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), err.Error())
			return tccommon.RetryError(err)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response.Response.FileSystemId == nil {
			err = fmt.Errorf("file system id is nil")
			return resource.NonRetryableError(err)
		}
		fsId = *response.Response.FileSystemId
		return nil
	})
	if err != nil {
		return err
	}
	d.SetId(fsId)

	// wait for success status
	err = resource.Retry(d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
		fileSystems, errRet := cfsService.DescribeFileSystem(ctx, fsId, "", "")
		if errRet != nil {
			return tccommon.RetryError(errRet, tccommon.InternalError)
		}
		if len(fileSystems) < 1 {
			return resource.RetryableError(fmt.Errorf("file system %s not exist", fsId))
		}
		if *fileSystems[0].LifeCycleState == CFS_FILE_SYSTEM_STATUS_CREATING {
			return resource.RetryableError(fmt.Errorf("file system status is %s, retry...", *fileSystems[0].LifeCycleState))
		}
		return nil
	})
	if err != nil {
		return err
	}
	if tags := helper.GetTags(d, "tags"); len(tags) > 0 {
		tcClient := meta.(tccommon.ProviderMeta).GetAPIV3Conn()
		tagService := svctag.NewTagService(tcClient)
		resourceName := tccommon.BuildTagResourceName("cfs", "filesystem", tcClient.Region, d.Id())
		if err := tagService.ModifyTags(ctx, resourceName, tags, nil); err != nil {
			return err
		}
	}

	return resourceTencentCloudCfsFileSystemRead(d, meta)
}

func resourceTencentCloudCfsFileSystemRead(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cfs_file_system.read")()
	defer tccommon.InconsistentCheck(d, meta)()

	logId := tccommon.GetLogId(tccommon.ContextNil)
	ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)

	fsId := d.Id()
	cfsService := CfsService{
		client: meta.(tccommon.ProviderMeta).GetAPIV3Conn(),
	}
	var fileSystem *cfs.FileSystemInfo
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		fileSystems, errRet := cfsService.DescribeFileSystem(ctx, fsId, "", "")
		if errRet != nil {
			return tccommon.RetryError(errRet, tccommon.InternalError)
		}
		if len(fileSystems) > 0 {
			fileSystem = fileSystems[0]
		}
		return nil
	})
	if err != nil {
		return err
	}
	if fileSystem == nil {
		d.SetId("")
		return nil
	}

	_ = d.Set("name", fileSystem.FsName)
	_ = d.Set("availability_zone", fileSystem.Zone)
	_ = d.Set("access_group_id", fileSystem.PGroup.PGroupId)
	_ = d.Set("protocol", fileSystem.Protocol)
	_ = d.Set("create_time", fileSystem.CreationTime)
	_ = d.Set("storage_type", fileSystem.StorageType)
	_ = d.Set("capacity", fileSystem.SizeLimit)
	if fileSystem.Encrypted != nil {
		_ = d.Set("encrypted", *fileSystem.Encrypted)
	}
	if fileSystem.KmsKeyId != nil {
		_ = d.Set("kms_key_id", fileSystem.KmsKeyId)
	}
	if fileSystem.AutoSnapshotPolicyId != nil {
		_ = d.Set("auto_snapshot_policy_id", fileSystem.AutoSnapshotPolicyId)
	}
	if fileSystem.Version != nil {
		_ = d.Set("cfs_version", fileSystem.Version)
	}
	if fileSystem.MetaType != nil {
		_ = d.Set("meta_type", fileSystem.MetaType)
	}
	if fileSystem.Scenario != nil {
		_ = d.Set("scenario", fileSystem.Scenario)
	}

	var mountTarget *cfs.MountInfo
	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		targets, errRet := cfsService.DescribeMountTargets(ctx, fsId)
		if errRet != nil {
			return tccommon.RetryError(errRet, tccommon.InternalError)
		}
		if len(targets) > 0 {
			mountTarget = targets[0]
		}
		return nil
	})
	if err != nil {
		return err
	}
	tcClient := meta.(tccommon.ProviderMeta).GetAPIV3Conn()
	tagService := svctag.NewTagService(tcClient)
	tags, err := tagService.DescribeResourceTags(ctx, "cfs", "filesystem", tcClient.Region, d.Id())
	if err != nil {
		return err
	}

	_ = d.Set("tags", tags)

	if mountTarget != nil {
		_ = d.Set("vpc_id", mountTarget.VpcId)
		_ = d.Set("subnet_id", mountTarget.SubnetId)
		_ = d.Set("mount_ip", mountTarget.IpAddress)
		_ = d.Set("ccn_id", mountTarget.CcnID)
		_ = d.Set("cidr_block", mountTarget.CidrBlock)
		_ = d.Set("net_interface", mountTarget.NetworkInterface)
		_ = d.Set("fs_id", mountTarget.FSID)
	}

	return nil
}

func resourceTencentCloudCfsFileSystemUpdate(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cfs_file_system.update")()
	logId := tccommon.GetLogId(tccommon.ContextNil)
	ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
	fsId := d.Id()
	cfsService := CfsService{
		client: meta.(tccommon.ProviderMeta).GetAPIV3Conn(),
	}

	immutableArgs := []string{"ccn_id", "cidr_block", "net_interface", "encrypted", "kms_key_id", "snapshot_id", "auto_snapshot_policy_id", "enable_auto_scale_up", "cfs_version", "meta_type", "scenario"}

	for _, v := range immutableArgs {
		if d.HasChange(v) {
			return fmt.Errorf("argument `%s` cannot be changed", v)
		}
	}

	d.Partial(true)

	if d.HasChange("name") {
		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			errRet := cfsService.ModifyFileSystemName(ctx, fsId, d.Get("name").(string))
			if errRet != nil {
				return tccommon.RetryError(errRet)
			}
			return nil
		})
		if err != nil {
			return err
		}

	}

	if d.HasChange("access_group_id") {
		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			errRet := cfsService.ModifyFileSystemAccessGroup(ctx, fsId, d.Get("access_group_id").(string))
			if errRet != nil {
				return tccommon.RetryError(errRet)
			}
			return nil
		})
		if err != nil {
			return err
		}

	}

	if d.HasChange("tags") {

		oldValue, newValue := d.GetChange("tags")
		replaceTags, deleteTags := svctag.DiffTags(oldValue.(map[string]interface{}), newValue.(map[string]interface{}))

		tcClient := meta.(tccommon.ProviderMeta).GetAPIV3Conn()
		tagService := svctag.NewTagService(tcClient)
		resourceName := tccommon.BuildTagResourceName("cfs", "filesystem", tcClient.Region, d.Id())
		err := tagService.ModifyTags(ctx, resourceName, replaceTags, deleteTags)
		if err != nil {
			return err
		}

	}

	if d.HasChange("capacity") {
		_, newCapacity := d.GetChange("capacity")
		newCap := newCapacity.(int)

		// Call ScaleUpFileSystem API
		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			errRet := cfsService.ScaleUpFileSystem(ctx, fsId, uint64(newCap))
			if errRet != nil {
				return tccommon.RetryError(errRet)
			}
			return nil
		})
		if err != nil {
			return err
		}

		// Wait for expansion to complete by polling LifeCycleState
		err = resource.Retry(d.Timeout(schema.TimeoutUpdate), func() *resource.RetryError {
			instance, errRet := cfsService.DescribeFileSystemById(ctx, fsId)
			if errRet != nil {
				return resource.NonRetryableError(errRet)
			}

			if instance == nil {
				return resource.NonRetryableError(fmt.Errorf("file system %s not found", fsId))
			}

			if instance.LifeCycleState == nil {
				return resource.NonRetryableError(fmt.Errorf("file system %s LifeCycleState is nil", fsId))
			}

			state := *instance.LifeCycleState
			if state == "available" {
				return nil // Expansion completed
			}
			if state == "expanding" {
				return resource.RetryableError(fmt.Errorf("waiting for file system expansion to complete, current state: %s", state))
			}
			return resource.NonRetryableError(fmt.Errorf("unexpected file system state during expansion: %s", state))
		})
		if err != nil {
			return fmt.Errorf("error waiting for file system expansion: %w. Please check the file system status in the console", err)
		}
	}

	d.Partial(false)

	return resourceTencentCloudCfsFileSystemRead(d, meta)
}

func resourceTencentCloudCfsFileSystemDelete(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cfs_file_system.delete")()
	logId := tccommon.GetLogId(tccommon.ContextNil)
	ctx := context.WithValue(context.TODO(), tccommon.LogIdKey, logId)

	fsId := d.Id()
	cfsService := CfsService{
		client: meta.(tccommon.ProviderMeta).GetAPIV3Conn(),
	}
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		errRet := cfsService.DeleteFileSystem(ctx, fsId)
		if errRet != nil {
			return tccommon.RetryError(errRet)
		}
		return nil
	})
	if err != nil {
		return err
	}

	return nil
}
