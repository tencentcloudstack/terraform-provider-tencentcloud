package cdwdoris

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	cdwdorisv20211228 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cdwdoris/v20211228"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/helper"
)

func ResourceTencentCloudCdwdorisInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudCdwdorisInstanceCreate,
		Read:   resourceTencentCloudCdwdorisInstanceRead,
		Update: resourceTencentCloudCdwdorisInstanceUpdate,
		Delete: resourceTencentCloudCdwdorisInstanceDelete,
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"zone": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Availability zone.",
			},
			"fe_spec": {
				Type:        schema.TypeList,
				Required:    true,
				MaxItems:    1,
				Description: "FE specifications. Note: `spec_name` and `count` are mutable after creation. Changing `spec_name` calls `ScaleUpInstance` (product docs 102606) to modify the node specification; when `count` increases, `ScaleOutInstance` (product docs 102607) is called with `InstanceId`, `Type=FE`, `NodeCount` and `HaType`; when `count` decreases, `ReduceInstance` (product docs 109429) is called for scale-in. The `del_hosts` field is only valid on scale-in: if `del_hosts` is set, the specified node IPs are removed directly; otherwise `DescribeInstanceNodes` (product docs 102616) is called to fetch node IPs and the nodes exceeding the new `count` are removed.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"del_hosts": {
							Type:        schema.TypeList,
							Optional:    true,
							Elem:        &schema.Schema{Type: schema.TypeString},
							Description: "Node IP list to delete on scale-in, only valid when `count` decreases. If set, the specified nodes are removed directly by `ReduceInstance`; if not set, `DescribeInstanceNodes` is called to fetch node IPs and the nodes exceeding the new `count` are removed. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"spec_name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Specification name. Mutable after creation, modified by `ScaleUpInstance` (product docs 102606).",
						},
						"count": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "Quantities. Mutable after creation: increase triggers `ScaleOutInstance`, decrease triggers `ReduceInstance` scale-in.",
						},
						"disk_size": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "Cloud disk size.",
						},
					},
				},
			},
			"be_spec": {
				Type:        schema.TypeList,
				Required:    true,
				MaxItems:    1,
				Description: "BE specifications. Note: `spec_name` and `count` are mutable after creation. Changing `spec_name` calls `ScaleUpInstance` (product docs 102606) to modify the node specification; when `count` increases, `ScaleOutInstance` (product docs 102607) is called with `InstanceId`, `Type=BE`, `NodeCount` and `HaType`; when `count` decreases, `ReduceInstance` (product docs 109429) is called for scale-in. The `del_hosts` field is only valid on scale-in: if `del_hosts` is set, the specified node IPs are removed directly; otherwise `DescribeInstanceNodes` (product docs 102616) is called to fetch node IPs and the nodes exceeding the new `count` are removed.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"del_hosts": {
							Type:        schema.TypeList,
							Optional:    true,
							Elem:        &schema.Schema{Type: schema.TypeString},
							Description: "Node IP list to delete on scale-in, only valid when `count` decreases. If set, the specified nodes are removed directly by `ReduceInstance`; if not set, `DescribeInstanceNodes` is called to fetch node IPs and the nodes exceeding the new `count` are removed. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"spec_name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Specification name. Mutable after creation, modified by `ScaleUpInstance` (product docs 102606).",
						},
						"count": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "Quantities. Mutable after creation: increase triggers `ScaleOutInstance`, decrease triggers `ReduceInstance` scale-in.",
						},
						"disk_size": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "Cloud disk size.",
						},
					},
				},
			},
			"ha_flag": {
				Type:        schema.TypeBool,
				Required:    true,
				Description: "Whether it is highly available.",
			},
			"user_vpc_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "User VPCID.",
			},
			"user_subnet_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "User subnet ID.",
			},
			"product_version": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Product version number.",
			},
			"charge_properties": {
				Type:        schema.TypeList,
				Required:    true,
				MaxItems:    1,
				Description: "Payment type.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"charge_type": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: tccommon.ValidateAllowedStringValue(CHARGE_TYPE),
							Description:  "Billing type: `PREPAID` for prepayment, and `POSTPAID_BY_HOUR` for postpayment. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"renew_flag": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "Whether to automatically renew. 1 means automatic renewal is enabled. Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"time_span": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "Billing duration Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"time_unit": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Billing time unit, and `m` means month, etc. Note: This field may return null, indicating that no valid values can be obtained.",
						},
					},
				},
			},
			"instance_name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Instance name.",
			},
			"doris_user_pwd": {
				Type:        schema.TypeString,
				Required:    true,
				Sensitive:   true,
				Description: "Database password.",
			},
			"tags": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Tag list.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"tag_key": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Tag key.",
						},
						"tag_value": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Tag value.",
						},
					},
				},
			},
			"ha_type": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "High availability type: 0 indicates non-high availability (only one FE, FeSpec.CreateInstanceSpec.Count=1), 1 indicates read high availability (at least 3 FEs must be deployed, FeSpec.CreateInstanceSpec.Count>=3, and it must be an odd number), 2 indicates read and write high availability (at least 5 FEs must be deployed, FeSpec.CreateInstanceSpec.Count>=5, and it must be an odd number).",
			},
			"case_sensitive": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Whether the table name is case sensitive, 0 refers to sensitive, 1 refers to insensitive, compared in lowercase; 2 refers to insensitive, and the table name is changed to lowercase for storage.",
			},
			"enable_multi_zones": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Whether to enable multi-availability zone.",
			},
			"user_multi_zone_infos": {
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Description: "After the Multi-AZ is enabled, all user's Availability Zones and Subnets information are shown.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"zone": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Availability zone Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"subnet_id": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Subnet ID Note: This field may return null, indicating that no valid values can be obtained.",
						},
						"subnet_ip_num": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "The number of available IP addresses in the current subnet Note: This field may return null, indicating that no valid values can be obtained.",
						},
					},
				},
			},
			"is_ssc": {
				Type:        schema.TypeBool,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				Description: "Whether it is storage-compute separation. Default is false.",
			},
			"disk_encrypt": {
				Type:        schema.TypeInt,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				Description: "Disk encryption. Immutable after creation. `0` - disable, `1` - enable. Default is `0`.",
			},
			"eip": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Elastic network interface address. Note: This field may return null, indicating that no valid values can be obtained.",
			},
			"security_group_ids": {
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "Security Group Id list.",
			},
			"workload_group_status": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: tccommon.ValidateAllowedStringValue(WORKLOAD_GROUP_STATUS),
				Description:  "Whether to enable resource group. `open` - enable, `close` - disable.",
			},
		},
	}
}

func resourceTencentCloudCdwdorisInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cdwdoris_instance.create")()
	defer tccommon.InconsistentCheck(d, meta)()

	var (
		logId               = tccommon.GetLogId(tccommon.ContextNil)
		ctx                 = tccommon.NewResourceLifeCycleHandleFuncContext(context.Background(), logId, d, meta)
		request             = cdwdorisv20211228.NewCreateInstanceNewRequest()
		response            = cdwdorisv20211228.NewCreateInstanceNewResponse()
		instanceId          string
		workloadGroupStatus string
	)

	if v, ok := d.GetOk("zone"); ok {
		request.Zone = helper.String(v.(string))
	}

	if feSpecMap, ok := helper.InterfacesHeadMap(d, "fe_spec"); ok {
		createInstanceSpec := cdwdorisv20211228.CreateInstanceSpec{}
		if v, ok := feSpecMap["spec_name"]; ok {
			createInstanceSpec.SpecName = helper.String(v.(string))
		}

		if v, ok := feSpecMap["count"]; ok {
			createInstanceSpec.Count = helper.IntUint64(v.(int))
		}

		if v, ok := feSpecMap["disk_size"]; ok {
			createInstanceSpec.DiskSize = helper.IntUint64(v.(int))
		}

		request.FeSpec = &createInstanceSpec
	}

	if beSpecMap, ok := helper.InterfacesHeadMap(d, "be_spec"); ok {
		createInstanceSpec2 := cdwdorisv20211228.CreateInstanceSpec{}
		if v, ok := beSpecMap["spec_name"]; ok {
			createInstanceSpec2.SpecName = helper.String(v.(string))
		}

		if v, ok := beSpecMap["count"]; ok {
			createInstanceSpec2.Count = helper.IntUint64(v.(int))
		}

		if v, ok := beSpecMap["disk_size"]; ok {
			createInstanceSpec2.DiskSize = helper.IntUint64(v.(int))
		}

		request.BeSpec = &createInstanceSpec2
	}

	if v, ok := d.GetOkExists("ha_flag"); ok {
		request.HaFlag = helper.Bool(v.(bool))
	}

	if v, ok := d.GetOk("user_vpc_id"); ok {
		request.UserVPCId = helper.String(v.(string))
	}

	if v, ok := d.GetOk("user_subnet_id"); ok {
		request.UserSubnetId = helper.String(v.(string))
	}

	if v, ok := d.GetOk("product_version"); ok {
		request.ProductVersion = helper.String(v.(string))
	}

	if chargePropertiesMap, ok := helper.InterfacesHeadMap(d, "charge_properties"); ok {
		chargeProperties := cdwdorisv20211228.ChargeProperties{}
		if v, ok := chargePropertiesMap["charge_type"]; ok {
			chargeProperties.ChargeType = helper.String(v.(string))
		}

		if v, ok := chargePropertiesMap["renew_flag"]; ok {
			chargeProperties.RenewFlag = helper.IntInt64(v.(int))
		}

		if v, ok := chargePropertiesMap["time_span"]; ok {
			chargeProperties.TimeSpan = helper.IntInt64(v.(int))
		}

		if v, ok := chargePropertiesMap["time_unit"]; ok {
			chargeProperties.TimeUnit = helper.String(v.(string))
		}

		request.ChargeProperties = &chargeProperties
	}

	if v, ok := d.GetOk("instance_name"); ok {
		request.InstanceName = helper.String(v.(string))
	}

	if v, ok := d.GetOk("doris_user_pwd"); ok {
		request.DorisUserPwd = helper.String(v.(string))
	}

	if v, ok := d.GetOk("tags"); ok {
		for _, item := range v.([]interface{}) {
			tagsMap := item.(map[string]interface{})
			tag := cdwdorisv20211228.Tag{}
			if v, ok := tagsMap["tag_key"]; ok {
				tag.TagKey = helper.String(v.(string))
			}

			if v, ok := tagsMap["tag_value"]; ok {
				tag.TagValue = helper.String(v.(string))
			}

			request.Tags = append(request.Tags, &tag)
		}
	}

	if v, ok := d.GetOkExists("ha_type"); ok {
		request.HaType = helper.IntInt64(v.(int))
	}

	if v, ok := d.GetOkExists("case_sensitive"); ok {
		request.CaseSensitive = helper.IntInt64(v.(int))
	}

	if v, ok := d.GetOkExists("enable_multi_zones"); ok {
		request.EnableMultiZones = helper.Bool(v.(bool))
	}

	if userMultiZoneInfosMap, ok := helper.InterfacesHeadMap(d, "user_multi_zone_infos"); ok {
		networkInfo := cdwdorisv20211228.NetworkInfo{}
		if v, ok := userMultiZoneInfosMap["zone"]; ok {
			networkInfo.Zone = helper.String(v.(string))
		}

		if v, ok := userMultiZoneInfosMap["subnet_id"]; ok {
			networkInfo.SubnetId = helper.String(v.(string))
		}

		if v, ok := userMultiZoneInfosMap["subnet_ip_num"]; ok {
			networkInfo.SubnetIpNum = helper.IntInt64(v.(int))
		}

		request.UserMultiZoneInfos = &networkInfo
	}

	if v, ok := d.GetOkExists("is_ssc"); ok {
		request.IsSSC = helper.Bool(v.(bool))
	}

	if v, ok := d.GetOkExists("disk_encrypt"); ok {
		request.DiskEncrypt = helper.IntInt64(v.(int))
	}

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().CreateInstanceNewWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Create cdwdoris instance failed, Response is nil"))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create cdwdoris instance failed, reason:%+v", logId, err)
		return err
	}

	if response.Response.InstanceId == nil || *response.Response.InstanceId == "" {
		return fmt.Errorf("InstanceId is nil")
	}

	instanceId = *response.Response.InstanceId
	d.SetId(instanceId)

	// wait
	waitRequest := cdwdorisv20211228.NewDescribeInstanceStateRequest()
	waitRequest.InstanceId = &instanceId
	err = resource.Retry(d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
		result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().DescribeInstanceStateWithContext(ctx, waitRequest)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe cdwdoris instance state failed, Response is nil"))
		}

		if result.Response.InstanceState == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe cdwdoris instance state failed, InstanceState is nil"))
		}

		if *result.Response.InstanceState != INSTANCE_STATE_SERVING {
			return resource.RetryableError(fmt.Errorf("instance status is %s, retry...", *result.Response.InstanceState))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create cdwdoris instance failed, reason:%+v", logId, err)
		return err
	}

	if v, ok := d.GetOk("security_group_ids"); ok {
		securityGroupIds := v.([]interface{})
		tmpList := make([]*string, 0, len(securityGroupIds))
		for _, item := range securityGroupIds {
			securityGroupId := item.(string)
			tmpList = append(tmpList, &securityGroupId)
		}

		sgRequest := cdwdorisv20211228.NewModifySecurityGroupsRequest()
		sgRequest.InstanceId = &instanceId
		sgRequest.ModifySecurityGroupIds = tmpList
		err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().ModifySecurityGroupsWithContext(ctx, sgRequest)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			return nil
		})

		if err != nil {
			log.Printf("[CRITAL]%s modify cdwdoris Security Groups failed, reason:%+v", logId, err)
			return err
		}
	}

	if v, ok := d.GetOk("workload_group_status"); ok {
		workloadGroupStatus = v.(string)
		if workloadGroupStatus == WORKLOAD_GROUP_STATUS_OPEN {
			workloadGroupStatusRequest := cdwdorisv20211228.NewModifyWorkloadGroupStatusRequest()
			workloadGroupStatusRequest.InstanceId = &instanceId
			workloadGroupStatusRequest.OperationType = &workloadGroupStatus
			err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
				result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().ModifyWorkloadGroupStatusWithContext(ctx, workloadGroupStatusRequest)
				if e != nil {
					return tccommon.RetryError(e)
				} else {
					log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
				}

				return nil
			})

			if err != nil {
				log.Printf("[CRITAL]%s modify cdwdoris instance workload group status failed, reason:%+v", logId, err)
				return err
			}

			// wait
			err = resource.Retry(d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
				result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().DescribeInstanceStateWithContext(ctx, waitRequest)
				if e != nil {
					return tccommon.RetryError(e)
				} else {
					log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
				}

				if result == nil || result.Response == nil {
					return resource.NonRetryableError(fmt.Errorf("Describe cdwdoris instance state failed, Response is nil"))
				}

				if result.Response.InstanceState == nil {
					return resource.NonRetryableError(fmt.Errorf("Describe cdwdoris instance state failed, InstanceState is nil"))
				}

				if *result.Response.InstanceState != INSTANCE_STATE_SERVING {
					return resource.RetryableError(fmt.Errorf("instance status is %s, retry...", *result.Response.InstanceState))
				}

				return nil
			})

			if err != nil {
				log.Printf("[CRITAL]%s modify cdwdoris instance workload group status failed, reason:%+v", logId, err)
				return err
			}
		}
	}

	return resourceTencentCloudCdwdorisInstanceRead(d, meta)
}

func resourceTencentCloudCdwdorisInstanceRead(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cdwdoris_instance.read")()
	defer tccommon.InconsistentCheck(d, meta)()

	var (
		logId      = tccommon.GetLogId(tccommon.ContextNil)
		ctx        = tccommon.NewResourceLifeCycleHandleFuncContext(context.Background(), logId, d, meta)
		service    = CdwdorisService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}
		instanceId = d.Id()
	)

	respData, err := service.DescribeCdwdorisInstanceById(ctx, instanceId)
	if err != nil {
		return err
	}

	if respData == nil {
		log.Printf("[WARN]%s resource `tencentcloud_cdwdoris_instance` [%s] not found, please check if it has been deleted.", logId, d.Id())
		d.SetId("")
		return nil
	}

	if respData.InstanceName != nil {
		_ = d.Set("instance_name", respData.InstanceName)
	}

	if respData.Version != nil {
		_ = d.Set("product_version", respData.Version)
	}

	if respData.Zone != nil {
		_ = d.Set("zone", respData.Zone)
	}

	if respData.VpcId != nil {
		_ = d.Set("user_vpc_id", respData.VpcId)
	}

	if respData.SubnetId != nil {
		_ = d.Set("user_subnet_id", respData.SubnetId)
	}

	var diskEncrypt *int64
	if respData.MasterSummary != nil {
		masterSummaryMap := map[string]interface{}{}
		if respData.MasterSummary.Spec != nil {
			masterSummaryMap["spec_name"] = respData.MasterSummary.Spec
		}

		if respData.MasterSummary.NodeSize != nil {
			masterSummaryMap["count"] = respData.MasterSummary.NodeSize
		}

		if respData.MasterSummary.Disk != nil {
			masterSummaryMap["disk_size"] = respData.MasterSummary.Disk
		}

		if respData.MasterSummary.Encrypt != nil {
			diskEncrypt = respData.MasterSummary.Encrypt
		}

		_ = d.Set("fe_spec", []interface{}{masterSummaryMap})
	}

	if respData.CoreSummary != nil {
		coreSummaryMap := map[string]interface{}{}
		if respData.CoreSummary.Spec != nil {
			coreSummaryMap["spec_name"] = respData.CoreSummary.Spec
		}

		if respData.CoreSummary.NodeSize != nil {
			coreSummaryMap["count"] = respData.CoreSummary.NodeSize
		}

		if respData.CoreSummary.Disk != nil {
			coreSummaryMap["disk_size"] = respData.CoreSummary.Disk
		}

		if respData.CoreSummary.Encrypt != nil {
			diskEncrypt = respData.CoreSummary.Encrypt
		}

		_ = d.Set("be_spec", []interface{}{coreSummaryMap})
	}

	if diskEncrypt != nil {
		_ = d.Set("disk_encrypt", diskEncrypt)
	}

	if respData.Eip != nil {
		_ = d.Set("eip", respData.Eip)
	}

	if respData.HA != nil {
		if *respData.HA == "true" {
			_ = d.Set("ha_flag", true)
		} else {
			_ = d.Set("ha_flag", false)
		}
	}

	if respData.HaType != nil {
		_ = d.Set("ha_type", respData.HaType)
	}

	if respData.Tags != nil {
		tagsList := make([]map[string]interface{}, 0, len(respData.Tags))
		for _, tags := range respData.Tags {
			tagsMap := map[string]interface{}{}
			if tags.TagKey != nil {
				tagsMap["tag_key"] = tags.TagKey
			}

			if tags.TagValue != nil {
				tagsMap["tag_value"] = tags.TagValue
			}

			tagsList = append(tagsList, tagsMap)
		}

		_ = d.Set("tags", tagsList)
	}

	if respData.BindSGs != nil {
		tmpList := make([]string, 0, len(respData.BindSGs))
		for _, item := range respData.BindSGs {
			tmpList = append(tmpList, *item)
		}

		_ = d.Set("security_group_ids", tmpList)
	}

	respData1, err := service.DescribeCdwdorisWorkloadGroupsById(ctx, instanceId)
	if err != nil {
		return err
	}

	var workloadGroupStatus string
	if respData1 != nil {
		if respData1.Status != nil {
			workloadGroupStatus = *respData1.Status
		}
	}

	_ = d.Set("workload_group_status", workloadGroupStatus)

	if strings.HasPrefix(instanceId, DISABLE_SSC_PREFIX) {
		_ = d.Set("is_ssc", false)
	}

	if strings.HasPrefix(instanceId, ENABLE_SSC_PREFIX) {
		_ = d.Set("is_ssc", true)
	}

	return nil
}

func resourceTencentCloudCdwdorisInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cdwdoris_instance.update")()
	defer tccommon.InconsistentCheck(d, meta)()

	var (
		logId      = tccommon.GetLogId(tccommon.ContextNil)
		ctx        = tccommon.NewResourceLifeCycleHandleFuncContext(context.Background(), logId, d, meta)
		instanceId = d.Id()
	)

	immutableArgs := []string{"zone", "ha_flag", "user_vpc_id", "user_subnet_id", "product_version", "charge_type", "charge_properties", "doris_user_pwd", "tags", "case_sensitive", "enable_multi_zones", "user_multi_zone_infos", "is_ssc", "disk_encrypt"}
	for _, v := range immutableArgs {
		if d.HasChange(v) {
			return fmt.Errorf("argument `%s` cannot be changed", v)
		}
	}

	if d.HasChange("instance_name") {
		request := cdwdorisv20211228.NewModifyInstanceRequest()
		request.InstanceId = &instanceId
		if v, ok := d.GetOk("instance_name"); ok {
			request.InstanceName = helper.String(v.(string))
		}

		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().ModifyInstanceWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			return nil
		})

		if err != nil {
			log.Printf("[CRITAL]%s update cdwdoris instance instance_name failed, reason:%+v", logId, err)
			return err
		}
	}

	if d.HasChange("fe_spec") {
		if err := modifyCdwdorisInstanceSpec(ctx, d, meta, instanceId, SCALE_TYPE_MASTER, "fe_spec"); err != nil {
			log.Printf("[CRITAL]%s update cdwdoris instance fe_spec failed, reason:%+v", logId, err)
			return err
		}
	}

	if d.HasChange("be_spec") {
		if err := modifyCdwdorisInstanceSpec(ctx, d, meta, instanceId, SCALE_TYPE_CORE, "be_spec"); err != nil {
			log.Printf("[CRITAL]%s update cdwdoris instance be_spec failed, reason:%+v", logId, err)
			return err
		}
	}

	if d.HasChange("security_group_ids") {
		oldValue, newValue := d.GetChange("security_group_ids")
		oldSecurityGroupIds := oldValue.([]interface{})
		newSecurityGroupIds := newValue.([]interface{})
		tmpOld := make([]*string, 0, len(oldSecurityGroupIds))
		tmpNew := make([]*string, 0, len(newSecurityGroupIds))
		for _, item := range oldSecurityGroupIds {
			securityGroupId := item.(string)
			tmpOld = append(tmpOld, &securityGroupId)
		}

		for _, item := range newSecurityGroupIds {
			securityGroupId := item.(string)
			tmpNew = append(tmpNew, &securityGroupId)
		}

		request := cdwdorisv20211228.NewModifySecurityGroupsRequest()
		request.InstanceId = &instanceId
		request.OldSecurityGroupIds = tmpOld
		request.ModifySecurityGroupIds = tmpNew
		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().ModifySecurityGroupsWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			return nil
		})

		if err != nil {
			log.Printf("[CRITAL]%s modify cdwdoris Security Groups failed, reason:%+v", logId, err)
			return err
		}
	}

	if d.HasChange("workload_group_status") {
		workloadGroupStatus := d.Get("workload_group_status").(string)
		request := cdwdorisv20211228.NewModifyWorkloadGroupStatusRequest()
		request.InstanceId = &instanceId
		request.OperationType = &workloadGroupStatus
		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().ModifyWorkloadGroupStatusWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			return nil
		})

		if err != nil {
			log.Printf("[CRITAL]%s modify cdwdoris instance workload group status failed, reason:%+v", logId, err)
			return err
		}

		// the change API is asynchronous: wait for it to finish
		if err := waitCdwdorisInstanceServing(ctx, d, meta, instanceId); err != nil {
			log.Printf("[CRITAL]%s modify cdwdoris instance workload group status failed, reason:%+v", logId, err)
			return err
		}
	}

	return resourceTencentCloudCdwdorisInstanceRead(d, meta)
}

func modifyCdwdorisInstanceSpec(ctx context.Context, d *schema.ResourceData, meta interface{}, instanceId, nodeType, specKey string) error {
	var (
		logId   = tccommon.GetLogId(ctx)
		service = CdwdorisService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}
	)

	oldList, newList := d.GetChange(specKey)
	oldSpec, newSpec := map[string]interface{}{}, map[string]interface{}{}
	if oldItems := oldList.([]interface{}); len(oldItems) > 0 {
		oldSpec = oldItems[0].(map[string]interface{})
	}
	if newItems := newList.([]interface{}); len(newItems) > 0 {
		newSpec = newItems[0].(map[string]interface{})
	}

	oldSpecName, _ := oldSpec["spec_name"].(string)
	newSpecName, _ := newSpec["spec_name"].(string)
	var oldCount, newCount int
	if v, ok := oldSpec["count"]; ok {
		oldCount = v.(int)
	}
	if v, ok := newSpec["count"]; ok {
		newCount = v.(int)
	}

	var haType int64
	if v, ok := d.GetOkExists("ha_type"); ok {
		haType = int64(v.(int))
	}

	// disk_size cannot be adjusted by any cdwdoris API, so fail fast instead of
	// ignoring the change: otherwise the update succeeds silently and the read
	// right after it restores the old disk size, leaving a permanent diff.
	oldDiskSize, _ := oldSpec["disk_size"].(int)
	newDiskSize, _ := newSpec["disk_size"].(int)
	if oldDiskSize > 0 && newDiskSize > 0 && oldDiskSize != newDiskSize {
		return fmt.Errorf("argument `%s.0.disk_size` cannot be changed, %d -> %d", specKey, oldDiskSize, newDiskSize)
	}

	// spec name changed, adjust node specification
	if newSpecName != oldSpecName && newSpecName != "" {
		request := cdwdorisv20211228.NewScaleUpInstanceRequest()
		request.InstanceId = &instanceId
		request.SpecName = &newSpecName
		request.Type = &nodeType
		request.CheckAuth = helper.Bool(false)
		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().ScaleUpInstanceWithContext(ctx, request)
			if e != nil || (result != nil && result.Response != nil && result.Response.ErrorMsg != nil && *result.Response.ErrorMsg != "") {
				err := fmt.Errorf("scale up cdwdoris instance %s nodes failed, reason:%+v, ErrorMsg: %s", specKey, e, *result.Response.ErrorMsg)
				return tccommon.RetryError(err)
			}
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			return nil
		})
		if err != nil {
			return fmt.Errorf("modify cdwdoris instance %s node name failed, reason:%+v", specKey, err)
		}

		// the change APIs are asynchronous: wait for this one before the next one
		if err := waitCdwdorisInstanceServing(ctx, d, meta, instanceId); err != nil {
			return err
		}
	}

	var delHosts []*string
	if v, ok := newSpec["del_hosts"]; ok {
		for _, item := range v.([]interface{}) {
			delHosts = append(delHosts, helper.String(item.(string)))
		}
	}

	// scale out: new count is greater than old count
	if oldCount > 0 && newCount > oldCount {
		request := cdwdorisv20211228.NewScaleOutInstanceRequest()
		request.InstanceId = &instanceId
		request.Type = &nodeType
		request.NodeCount = helper.IntUint64(newCount)
		request.HaType = &haType
		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().ScaleOutInstanceWithContext(ctx, request)
			if e != nil || (result != nil && result.Response != nil && result.Response.ErrorMsg != nil && *result.Response.ErrorMsg != "") {
				err := fmt.Errorf("scale out cdwdoris instance %s nodes failed, reason:%+v, ErrorMsg: %s", specKey, e, *result.Response.ErrorMsg)
				return tccommon.RetryError(err)
			}
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			return nil
		})
		if err != nil {
			return fmt.Errorf("scale out cdwdoris instance %s nodes failed, reason:%+v", specKey, err)
		}

		// the change APIs are asynchronous: wait for this one before the next one
		if err := waitCdwdorisInstanceServing(ctx, d, meta, instanceId); err != nil {
			return err
		}
	}

	// scale in: new count is less than old count
	if oldCount > 0 && newCount < oldCount {
		if len(delHosts) == 0 {
			// no del_hosts specified, fetch node IPs by DescribeInstanceNodes and remove the nodes exceeding the new count
			param := map[string]interface{}{
				"InstanceId": &instanceId,
				"NodeRole":   helper.String(NODE_ROLE_DATA),
			}
			nodes, _, err := service.DescribeCdwdorisInstanceNodesByFilter(ctx, param)
			if err != nil {
				return fmt.Errorf("describe cdwdoris instance nodes for scale-in failed, reason:%+v", err)
			}

			ips := make([]string, 0, len(nodes))
			for _, node := range nodes {
				if node.Ip == nil {
					continue
				}
				// skip FE master node, it cannot be removed
				if nodeType == NODE_TYPE_FE && node.FeRole != nil && *node.FeRole == FE_ROLE_MASTER {
					continue
				}
				ips = append(ips, *node.Ip)
			}

			removeCount := oldCount - newCount
			if len(ips) == 0 {
				// The role filter may match no node at all (for example an
				// instance that has no data node yet): fall back to every node of
				// the instance, so the last existing ip is removed by default.
				fallbackParam := map[string]interface{}{
					"InstanceId": &instanceId,
				}
				fallbackNodes, _, fallbackErr := service.DescribeCdwdorisInstanceNodesByFilter(ctx, fallbackParam)
				if fallbackErr != nil {
					return fmt.Errorf("describe cdwdoris instance nodes for scale-in failed, reason:%+v", fallbackErr)
				}
				for _, node := range fallbackNodes {
					if node.Ip == nil {
						continue
					}
					ips = append(ips, *node.Ip)
				}
			}

			if removeCount > len(ips) {
				return fmt.Errorf("scale-in %s node count %d is greater than available nodes %d, please set del_hosts manually", specKey, removeCount, len(ips))
			}

			for _, ip := range ips[len(ips)-removeCount:] {
				delHosts = append(delHosts, helper.String(ip))
			}
		}

		request := cdwdorisv20211228.NewReduceInstanceRequest()
		request.InstanceId = &instanceId
		request.DelHosts = delHosts
		request.Type = &nodeType
		request.HaType = &haType
		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().ReduceInstanceWithContext(ctx, request)
			if e != nil || (result != nil && result.Response != nil && result.Response.ErrorMsg != nil && *result.Response.ErrorMsg != "") {
				err := fmt.Errorf("reduce cdwdoris instance %s nodes failed, reason:%+v, ErrorMsg: %s", specKey, e, *result.Response.ErrorMsg)
				return tccommon.RetryError(err)
			}
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			return nil
		})
		if err != nil {
			return fmt.Errorf("scale in cdwdoris instance %s nodes failed, reason:%+v", specKey, err)
		}

		// the change APIs are asynchronous: wait for this one before the next one
		if err := waitCdwdorisInstanceServing(ctx, d, meta, instanceId); err != nil {
			return err
		}
	}

	return nil
}

// waitCdwdorisInstanceServing blocks until the instance is back to the serving
// state.
//
// The change APIs (ScaleUpInstance, ScaleOutInstance, ReduceInstance,
// ModifyWorkloadGroupStatus) are asynchronous and the cloud side only accepts
// the next change once the previous one has finished, so every caller waits
// right after its own change instead of once for the whole update. This also
// keeps a change that already succeeded visible, instead of hiding it behind a
// failure of the next one.
func waitCdwdorisInstanceServing(ctx context.Context, d *schema.ResourceData, meta interface{}, instanceId string) error {
	var logId = tccommon.GetLogId(ctx)

	// give the cloud side a moment to switch the instance out of serving
	time.Sleep(5 * time.Second)

	waitRequest := cdwdorisv20211228.NewDescribeInstanceStateRequest()
	waitRequest.InstanceId = &instanceId
	err := resource.Retry(d.Timeout(schema.TimeoutUpdate), func() *resource.RetryError {
		result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().DescribeInstanceStateWithContext(ctx, waitRequest)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, waitRequest.GetAction(), waitRequest.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe cdwdoris instance state failed, Response is nil"))
		}

		if result.Response.InstanceState == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe cdwdoris instance state failed, InstanceState is nil"))
		}

		if *result.Response.InstanceState != INSTANCE_STATE_SERVING {
			return resource.RetryableError(fmt.Errorf("instance status is %s, retry...", *result.Response.InstanceState))
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("wait for cdwdoris instance %s back to serving failed, reason:%+v", instanceId, err)
	}

	return nil
}

func resourceTencentCloudCdwdorisInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cdwdoris_instance.delete")()
	defer tccommon.InconsistentCheck(d, meta)()

	var (
		logId      = tccommon.GetLogId(tccommon.ContextNil)
		ctx        = tccommon.NewResourceLifeCycleHandleFuncContext(context.Background(), logId, d, meta)
		request    = cdwdorisv20211228.NewDestroyInstanceRequest()
		instanceId = d.Id()
		chargeType string
	)

	if chargePropertiesMap, ok := helper.InterfacesHeadMap(d, "charge_properties"); ok {
		if v, ok := chargePropertiesMap["charge_type"]; ok {
			chargeType = v.(string)
		}
	}

	request.InstanceId = &instanceId
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().DestroyInstanceWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete cdwdoris instance failed, reason:%+v", logId, err)
		return err
	}

	// wait
	describeRequest := cdwdorisv20211228.NewDescribeInstancesRequest()
	describeRequest.SearchInstanceId = helper.String(instanceId)
	if chargeType == CHARGE_TYPE_POSTPAID_BY_HOUR {
		err = resource.Retry(d.Timeout(schema.TimeoutDelete), func() *resource.RetryError {
			result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().DescribeInstancesWithContext(ctx, describeRequest)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("Describe cdwdoris instances failed, Response is nil"))
			}

			if len(result.Response.InstancesList) != 0 {
				instanceState := result.Response.InstancesList[0].Status
				return resource.RetryableError(fmt.Errorf("instance status is %s, retry...", *instanceState))
			}

			return nil
		})

		if err != nil {
			log.Printf("[CRITAL]%s delete cdwdoris instance failed, reason:%+v", logId, err)
			return err
		}
	} else {
		waitRequest := cdwdorisv20211228.NewDescribeInstanceStateRequest()
		waitRequest.InstanceId = &instanceId
		err = resource.Retry(d.Timeout(schema.TimeoutDelete), func() *resource.RetryError {
			result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().DescribeInstanceStateWithContext(ctx, waitRequest)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("Describe cdwdoris instances failed, Response is nil"))
			}

			if result.Response.InstanceState == nil {
				return resource.NonRetryableError(fmt.Errorf("Describe cdwdoris instance state failed, InstanceState is nil"))
			}

			if *result.Response.InstanceState != INSTANCE_STATE_ISOLATED {
				return resource.RetryableError(fmt.Errorf("instance status is %s, retry...", *result.Response.InstanceState))
			}

			return nil
		})

		if err != nil {
			log.Printf("[CRITAL]%s delete cdwdoris instance failed, reason:%+v", logId, err)
			return err
		}

		// prepaid need delete again
		if chargeType == CHARGE_TYPE_PREPAID {
			err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
				result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().DestroyInstanceWithContext(ctx, request)
				if e != nil || (result != nil && result.Response != nil && result.Response.ErrorMsg != nil && *result.Response.ErrorMsg != "") {
					err := fmt.Errorf("delete cdwdoris instance failed, reason:%+v, ErrorMsg: %s", e, *result.Response.ErrorMsg)
					return tccommon.RetryError(err)
				} else {
					log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
				}

				return nil
			})

			if err != nil {
				log.Printf("[CRITAL]%s delete cdwdoris instance failed, reason:%+v", logId, err)
				return err
			}

			err = resource.Retry(d.Timeout(schema.TimeoutDelete), func() *resource.RetryError {
				result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCdwdorisV20211228Client().DescribeInstancesWithContext(ctx, describeRequest)
				if e != nil {
					return tccommon.RetryError(e)
				} else {
					log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s] ", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
				}

				if result == nil || result.Response == nil {
					return resource.NonRetryableError(fmt.Errorf("Describe cdwdoris instances failed, Response is nil"))
				}

				if len(result.Response.InstancesList) != 0 {
					instanceState := result.Response.InstancesList[0].Status
					return resource.RetryableError(fmt.Errorf("instance status is %s, retry...", *instanceState))
				}

				return nil
			})

			if err != nil {
				log.Printf("[CRITAL]%s delete cdwdoris instance failed, reason:%+v", logId, err)
				return err
			}
		}
	}

	return nil
}
