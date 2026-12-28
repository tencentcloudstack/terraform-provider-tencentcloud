package cynosdb

import (
	"context"
	"fmt"
	"log"
	"time"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	svctag "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tag"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	cynosdb "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cynosdb/v20190107"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

//internal version: replace import begin, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
//internal version: replace import end, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.

func ResourceTencentCloudCynosdbClusterV2() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudCynosdbClusterV2Create,
		Read:   resourceTencentCloudCynosdbClusterV2Read,
		Update: resourceTencentCloudCynosdbClusterV2Update,
		Delete: resourceTencentCloudCynosdbClusterV2Delete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Schema: TencentCynosdbClusterBaseInfoV2(),
	}
}

func resourceTencentCloudCynosdbClusterV2Create(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cynosdb_cluster_v2.create")()

	var (
		logId          = tccommon.GetLogId(tccommon.ContextNil)
		ctx            = context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
		client         = meta.(tccommon.ProviderMeta).GetAPIV3Conn()
		cynosdbService = CynosdbService{client: client}
		tagService     = svctag.NewTagService(client)
		region         = client.Region
		//internal version: replace client begin, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
		//internal version: replace client end, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
		request = cynosdb.NewCreateClustersRequest()
	)
	//internal version: replace varId begin, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
	//internal version: replace varId end, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
	request.ProjectId = helper.IntInt64(d.Get("project_id").(int))
	request.Zone = helper.String(d.Get("available_zone").(string))
	request.VpcId = helper.String(d.Get("vpc_id").(string))
	request.SubnetId = helper.String(d.Get("subnet_id").(string))
	request.Port = helper.IntInt64(d.Get("port").(int))
	request.DbType = helper.String(d.Get("db_type").(string))
	request.DbVersion = helper.String(d.Get("db_version").(string))
	request.ClusterName = helper.String(d.Get("cluster_name").(string))
	request.AdminPassword = helper.String(d.Get("password").(string))
	request.RollbackStrategy = helper.String("noneRollback")

	if v, ok := d.GetOk("db_mode"); ok {
		request.DbMode = helper.String(v.(string))
	}

	if v, ok := d.GetOk("min_cpu"); ok {
		request.MinCpu = helper.Float64(v.(float64))
	}

	if v, ok := d.GetOk("max_cpu"); ok {
		request.MaxCpu = helper.Float64(v.(float64))
	}

	if v, ok := d.GetOk("auto_pause"); ok {
		request.AutoPause = helper.String(v.(string))
	}

	if v, ok := d.GetOk("auto_pause_delay"); ok {
		request.AutoPauseDelay = helper.IntInt64(v.(int))
	}

	if v, ok := d.GetOk("storage_limit"); ok {
		request.StorageLimit = helper.IntInt64(v.(int))
	}

	if v, ok := d.GetOk("storage_pay_mode"); ok {
		request.StoragePayMode = helper.IntInt64(v.(int))
	}

	if v, ok := d.GetOk("slave_zone"); ok {
		request.SlaveZone = helper.String(v.(string))
	}

	if v, ok := d.GetOk("sync_way"); ok {
		request.SyncWay = helper.String(v.(string))
	}

	if v, ok := d.GetOkExists("semi_sync_timeout"); ok {
		request.SemiSyncTimeout = helper.IntInt64(v.(int))
	}

	if v, ok := d.GetOkExists("instance_count"); ok {
		request.InstanceCount = helper.IntInt64(v.(int))
	}

	// set params
	if v, ok := d.GetOk("param_items"); ok {
		paramItems := v.([]interface{})
		request.ClusterParams = make([]*cynosdb.ParamItem, 0, len(paramItems))

		for i := range paramItems {
			item := paramItems[i].(map[string]interface{})
			name := item["name"].(string)
			value := item["current_value"].(string)
			param := &cynosdb.ParamItem{
				ParamName:    &name,
				CurrentValue: &value,
			}

			request.ClusterParams = append(request.ClusterParams, param)
		}
	}

	if v, ok := d.GetOk("prarm_template_id"); ok {
		request.ParamTemplateId = helper.IntInt64(v.(int))
	}

	if v, ok := d.GetOk("param_template_id"); ok {
		request.ParamTemplateId = helper.IntInt64(v.(int))
	}

	if v, ok := d.GetOk("instance_init_infos"); ok {
		for _, item := range v.([]interface{}) {
			value := item.(map[string]interface{})
			tmpInitInfo := cynosdb.InstanceInitInfo{}
			if v, ok := value["cpu"]; ok {
				tmpInitInfo.Cpu = helper.IntInt64(v.(int))
			}

			if v, ok := value["memory"]; ok {
				tmpInitInfo.Memory = helper.IntInt64(v.(int))
			}

			if v, ok := value["instance_type"]; ok {
				tmpInitInfo.InstanceType = helper.String(v.(string))
			}

			if v, ok := value["instance_count"]; ok {
				tmpInitInfo.InstanceCount = helper.IntInt64(v.(int))
			}

			if v, ok := value["min_ro_count"].(int); ok && v != 0 {
				tmpInitInfo.MinRoCount = helper.IntInt64(v)
			}

			if v, ok := value["max_ro_count"].(int); ok && v != 0 {
				tmpInitInfo.MaxRoCount = helper.IntInt64(v)
			}

			if v, ok := value["min_ro_cpu"].(float64); ok && v != 0 {
				tmpInitInfo.MinRoCpu = helper.Float64(v)
			}

			if v, ok := value["max_ro_cpu"].(float64); ok && v != 0 {
				tmpInitInfo.MaxRoCpu = helper.Float64(v)
			}

			if v, ok := value["device_type"].(string); ok && v != "" {
				tmpInitInfo.DeviceType = helper.String(v)
			}

			request.InstanceInitInfos = append(request.InstanceInitInfos, &tmpInitInfo)
		}
	}

	isServerless := d.Get("db_mode").(string) == CYNOSDB_SERVERLESS
	if v, ok := d.GetOk("instance_cpu_core"); ok {
		request.Cpu = helper.IntInt64(v.(int))
	} else if !isServerless {
		return fmt.Errorf("`instance_cpu_core` is required while creating non-serverless cluster")
	}

	if v, ok := d.GetOk("instance_memory_size"); ok {
		request.Memory = helper.IntInt64(v.(int))
	} else if !isServerless {
		return fmt.Errorf("`instance_memory_size` is required while creating non-serverless cluster")
	}

	if _, ok := d.GetOk("serverless_status_flag"); ok && !isServerless {
		return fmt.Errorf("cannot set `serverless_status_flag` while creating non-serverless cluster")
	}

	var chargeType int64 = 0
	//internal version: replace varCharge begin, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
	//internal version: replace varCharge end, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
	if v, ok := d.GetOk("charge_type"); ok {
		//internal version: replace strCharge begin, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
		//internal version: replace strCharge end, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
		if v == CYNOSDB_CHARGE_TYPE_PREPAID {
			chargeType = 1
			if vv, ok := d.GetOk("prepaid_period"); ok {
				request.TimeSpan = helper.IntInt64(vv.(int))
				request.TimeUnit = helper.String("m")
			} else {
				return fmt.Errorf("prepaid period can not be empty when charge type is %s", CYNOSDB_CHARGE_TYPE_PREPAID)
			}

			request.AutoRenewFlag = helper.IntInt64(d.Get("auto_renew_flag").(int))
		}
	}

	if v, ok := d.GetOkExists("auto_voucher"); ok {
		request.AutoVoucher = helper.IntInt64(v.(int))
	}

	if v, ok := d.GetOk("cynos_version"); ok && v != "" {
		request.CynosVersion = helper.String(v.(string))
	}

	request.PayMode = &chargeType
	var response *cynosdb.CreateClustersResponse
	var err error
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, err = meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCynosdbClient().CreateClusters(request)
		if err != nil {
			if e, ok := err.(*sdkErrors.TencentCloudSDKError); ok {
				if e.GetCode() == "InvalidParameterValue.DealNameNotFound" {
					return resource.RetryableError(fmt.Errorf("waiting billing status, retry..."))
				}
			}

			log.Printf("[CRITAL]%s api[%s] fail, reason:%s", logId, request.GetAction(), err.Error())
			//internal version: replace bpass begin, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
			//internal version: replace bpass end, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
			return tccommon.RetryError(err)
		}

		return nil
	})

	if err != nil {
		return err
	}

	if response != nil && response.Response != nil && len(response.Response.DealNames) < 1 {
		return fmt.Errorf("cynosdb cluster id count isn't 1")
	}

	//after 1.53.3 the response is async
	dealName := response.Response.DealNames[0]
	dealReq := cynosdb.NewDescribeResourcesByDealNameRequest()
	dealRes := cynosdb.NewDescribeResourcesByDealNameResponse()
	dealReq.DealName = dealName
	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		dealRes, err = meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCynosdbClient().DescribeResourcesByDealName(dealReq)
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, reason:%s", logId, request.GetAction(), err.Error())
			if sdkErr, ok := err.(*sdkErrors.TencentCloudSDKError); ok {
				if sdkErr.Code == "InvalidParameterValue.DealNameNotFound" {
					return resource.RetryableError(fmt.Errorf("DealName[%s] Not Found, retry... reason: %s", *dealName, err.Error()))
				}
			}

			return tccommon.RetryError(err)
		}

		return nil
	})

	if err != nil {
		return err
	}

	if dealRes != nil && dealRes.Response != nil && len(dealRes.Response.BillingResourceInfos) != 1 {
		return fmt.Errorf("cynosdb cluster id count isn't 1")
	}
	//internal version: replace normal begin, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
	id := *dealRes.Response.BillingResourceInfos[0].ClusterId
	//internal version: replace normal end, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
	d.SetId(id)

	//internal version: replace setTag begin, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
	//internal version: replace setTag end, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
	_, _, has, err := cynosdbService.DescribeClusterById(ctx, id)
	if err != nil {
		return err
	}

	if !has {
		return fmt.Errorf("[CRITAL]%s creating cynosdb cluster failed, cluster doesn't exist", logId)
	}

	// set tags
	if tags := helper.GetTags(d, "tags"); len(tags) > 0 {
		resourceName := tccommon.BuildTagResourceName("cynosdb", "instance", region, id)
		if err := tagService.ModifyTags(ctx, resourceName, tags, nil); err != nil {
			return err
		}
	}

	// set maintenance info
	_, cluster, _, err := cynosdbService.DescribeClusterById(ctx, id)
	if err != nil {
		return err
	}

	var rwInstanceId string
	for _, v := range cluster.InstanceSet {
		_, instance, has, err := cynosdbService.DescribeInstanceById(ctx, *v.InstanceId)
		if err != nil {
			return err
		}

		if !has {
			continue
		}

		if *instance.InstanceType == CYNOSDB_INSTANCE_RW_TYPE {
			rwInstanceId = *instance.InstanceId
			break
		}
	}

	// set maintenance info
	var weekdays []interface{}
	if v, ok := d.GetOk("instance_maintain_weekdays"); ok {
		weekdays = v.(*schema.Set).List()
	} else {
		weekdays = []interface{}{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	}

	reqWeekdays := make([]*string, 0, len(weekdays))
	for _, v := range weekdays {
		reqWeekdays = append(reqWeekdays, helper.String(v.(string)))
	}

	startTime := int64(d.Get("instance_maintain_start_time").(int))
	duration := int64(d.Get("instance_maintain_duration").(int))
	err = cynosdbService.ModifyMaintainPeriodConfig(ctx, rwInstanceId, startTime, duration, reqWeekdays)
	if err != nil {
		return err
	}

	// open ro group
	var openRoGroupFlag bool
	if v, ok := d.GetOkExists("open_ro_group"); ok {
		openRoGroupFlag = v.(bool)
		if openRoGroupFlag {
			flowId, err := cynosdbService.OpenClusterReadOnlyInstanceGroupAccess(ctx, id, helper.IntToStr(d.Get("port").(int)), nil)
			if err != nil {
				return err
			}

			// wait
			err = resource.Retry(5*tccommon.ReadRetryTimeout, func() *resource.RetryError {
				resp, e := cynosdbService.DescribeFlow(ctx, flowId)
				if e != nil {
					return resource.NonRetryableError(e)
				}

				if resp {
					return nil
				}

				return resource.RetryableError(fmt.Errorf("waiting for cynosdb cluster read only instance group access"))
			})

			if err != nil {
				return err
			}
		}
	}

	// set sg
	insGrps, err := cynosdbService.DescribeClusterInstanceGrps(ctx, id)
	if err != nil {
		return err
	}
	var rwGroupId string
	var roGroupId string
	var singleRoGroupIds []string
	for _, insGrp := range insGrps.Response.InstanceGroupInfoList {
		if *insGrp.Type == CYNOSDB_INSGRP_HA {
			rwGroupId = *insGrp.InstanceGroupId
		} else if *insGrp.Type == CYNOSDB_INSGRP_RO {
			roGroupId = *insGrp.InstanceGroupId
		} else if *insGrp.Type == CYNOSDB_INSGRP_SINGLERO {
			singleRoGroupIds = append(singleRoGroupIds, *insGrp.InstanceGroupId)
		}
	}

	if v, ok := d.GetOk("rw_group_sg"); ok {
		vv := v.([]interface{})
		vvv := make([]*string, 0, len(vv))
		for _, item := range vv {
			vvv = append(vvv, helper.String(item.(string)))
		}

		if err = cynosdbService.ModifyInsGrpSecurityGroups(ctx, rwGroupId, d.Get("available_zone").(string), vvv); err != nil {
			return err
		}
	}

	if vv, ok := d.GetOk("ro_group_sg"); ok {
		if openRoGroupFlag {
			tmpList := vv.([]interface{})
			sgIds := make([]*string, 0, len(tmpList))
			for _, item := range tmpList {
				sgIds = append(sgIds, helper.String(item.(string)))
			}

			if err = cynosdbService.ModifyInsGrpSecurityGroups(ctx, roGroupId, d.Get("available_zone").(string), sgIds); err != nil {
				return err
			}
		} else {
			return fmt.Errorf("`ro_group_sg` only can be set when `open_ro_group` is true")
		}
	}

	if v, ok := d.GetOk("single_ro_group_sg"); ok {
		vv := v.([]interface{})
		vvv := make([]*string, 0, len(vv))
		for _, item := range vv {
			vvv = append(vvv, helper.String(item.(string)))
		}

		for _, item := range singleRoGroupIds {
			if err = cynosdbService.ModifyInsGrpSecurityGroups(ctx, item, d.Get("available_zone").(string), vvv); err != nil {
				return err
			}
		}
	}

	// serverless status
	if v, ok := d.GetOk("serverless_status_flag"); ok {
		resume := v.(string) == "resume"
		err := cynosdbService.SwitchServerlessCluster(ctx, id, resume)
		if err != nil {
			return err
		}
	}

	return resourceTencentCloudCynosdbClusterV2Read(d, meta)
}

func resourceTencentCloudCynosdbClusterV2Read(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cynosdb_cluster_v2.read")()
	defer tccommon.InconsistentCheck(d, meta)()

	var (
		logId          = tccommon.GetLogId(tccommon.ContextNil)
		ctx            = context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
		client         = meta.(tccommon.ProviderMeta).GetAPIV3Conn()
		cynosdbService = CynosdbService{client: client}
		id             = d.Id()
	)

	item, cluster, has, err := cynosdbService.DescribeClusterById(ctx, id)
	if err != nil {
		return err
	}

	if !has {
		d.SetId("")
		return nil
	}

	_ = d.Set("project_id", cluster.ProjectID)
	_ = d.Set("available_zone", cluster.Zone)
	_ = d.Set("vpc_id", cluster.VpcId)
	_ = d.Set("subnet_id", cluster.SubnetId)
	_ = d.Set("port", cluster.Vport)
	_ = d.Set("db_type", cluster.DbType)
	_ = d.Set("db_version", cluster.DbVersion)
	_ = d.Set("cluster_name", cluster.ClusterName)
	_ = d.Set("charge_type", CYNOSDB_CHARGE_TYPE[*cluster.PayMode])
	_ = d.Set("charset", cluster.Charset)
	_ = d.Set("cluster_status", cluster.Status)
	_ = d.Set("create_time", cluster.CreateTime)
	_ = d.Set("storage_used", *cluster.UsedStorage/1000/1000)
	_ = d.Set("auto_renew_flag", *item.RenewFlag)
	_ = d.Set("serverless_status", cluster.ServerlessStatus)
	_ = d.Set("storage_pay_mode", cluster.StoragePayMode)

	if cluster.SlaveZones != nil && len(cluster.SlaveZones) > 0 {
		_ = d.Set("slave_zone", cluster.SlaveZones[0])
	}

	if cluster.SlaveZoneAttr != nil && len(cluster.SlaveZoneAttr) > 0 {
		if cluster.SlaveZoneAttr[0].BinlogSyncWay != nil {
			_ = d.Set("sync_way", cluster.SlaveZoneAttr[0].BinlogSyncWay)
		}

		if cluster.SlaveZoneAttr[0].SemiSyncTimeout != nil {
			_ = d.Set("semi_sync_timeout", cluster.SlaveZoneAttr[0].SemiSyncTimeout)
		}
	}

	if _, ok := d.GetOk("serverless_status_flag"); ok && *item.DbMode == CYNOSDB_SERVERLESS {
		status := *item.ServerlessStatus
		_ = d.Set("serverless_status_flag", status)
	}

	if _, ok := d.GetOk("db_mode"); ok || *item.DbMode == CYNOSDB_SERVERLESS || *item.DbMode == CYNOSDB_NORMAL {
		_ = d.Set("db_mode", item.DbMode)
	}

	if item.InstanceNum != nil {
		_ = d.Set("instance_count", item.InstanceNum)
	}

	//tag
	tagService := svctag.NewTagService(client)
	tags, err := tagService.DescribeResourceTags(ctx, "cynosdb", "instance", client.Region, id)
	if err != nil {
		return err
	}
	_ = d.Set("tags", tags)

	for _, v := range cluster.InstanceSet {
		_, instance, has, err := cynosdbService.DescribeInstanceById(ctx, *v.InstanceId)
		if err != nil {
			return err
		}

		if !has {
			continue
		}

		if *instance.InstanceType == CYNOSDB_INSTANCE_RW_TYPE {
			maintain, err := cynosdbService.DescribeMaintainPeriod(ctx, *v.InstanceId)
			if err != nil {
				return err
			}

			if *item.DbMode != CYNOSDB_SERVERLESS {
				_ = d.Set("instance_cpu_core", instance.Cpu)
				_ = d.Set("instance_memory_size", instance.Memory)
			}

			_ = d.Set("instance_id", instance.InstanceId)
			_ = d.Set("instance_name", instance.InstanceName)
			_ = d.Set("instance_status", instance.Status)
			_ = d.Set("instance_storage_size", instance.Storage)
			_ = d.Set("instance_maintain_weekdays", maintain.Response.MaintainWeekDays)
			_ = d.Set("instance_maintain_start_time", maintain.Response.MaintainStartTime)
			_ = d.Set("instance_maintain_duration", maintain.Response.MaintainDuration)
			break
		}
	}

	// instance group infos
	insGrps, err := cynosdbService.DescribeClusterInstanceGrps(ctx, id)
	if err != nil {
		return err
	}

	var rwGroupId string
	rwGroupIns := make([]map[string]interface{}, 0)
	rwGroupAddr := make([]map[string]interface{}, 0)
	var roGroupId string
	roGroupIns := make([]map[string]interface{}, 0)
	roGroupAddr := make([]map[string]interface{}, 0)
	singleRoGroupInfos := make([]map[string]interface{}, 0)
	singleRoGroupIns := make([]string, 0)
	for _, insGrp := range insGrps.Response.InstanceGroupInfoList {
		if *insGrp.Type == CYNOSDB_INSGRP_HA {
			rwGroupId = *insGrp.InstanceGroupId
			_ = d.Set("rw_group_id", rwGroupId)
			for _, rwIns := range insGrp.InstanceSet {
				rwGroupIns = append(rwGroupIns, map[string]interface{}{
					"instance_id":   *rwIns.InstanceId,
					"instance_name": *rwIns.InstanceName,
				})
			}

			rwGroupAddr = append(rwGroupAddr, map[string]interface{}{
				"ip":   *insGrp.Vip,
				"port": *insGrp.Vport,
			})
		} else if *insGrp.Type == CYNOSDB_INSGRP_RO {
			roGroupId = *insGrp.InstanceGroupId
			_ = d.Set("ro_group_id", roGroupId)
			_ = d.Set("open_ro_group", true)
			for _, roIns := range insGrp.InstanceSet {
				roGroupIns = append(roGroupIns, map[string]interface{}{
					"instance_id":   *roIns.InstanceId,
					"instance_name": *roIns.InstanceName,
				})
			}

			roGroupAddr = append(roGroupAddr, map[string]interface{}{
				"ip":   *insGrp.Vip,
				"port": *insGrp.Vport,
			})
		} else if *insGrp.Type == CYNOSDB_INSGRP_SINGLERO {
			singleRoGroupInstances := make([]map[string]interface{}, 0)
			for _, roIns := range insGrp.InstanceSet {
				singleRoGroupInstances = append(singleRoGroupInstances, map[string]interface{}{
					"instance_id":   *roIns.InstanceId,
					"instance_name": *roIns.InstanceName,
				})

				singleRoGroupIns = append(singleRoGroupIns, *roIns.InstanceId)
			}

			singleRoGroupAddrs := make([]map[string]interface{}, 0)
			singleRoGroupAddrs = append(singleRoGroupAddrs, map[string]interface{}{
				"ip":   *insGrp.Vip,
				"port": *insGrp.Vport,
			})

			singleRoGroupInfos = append(singleRoGroupInfos, map[string]interface{}{
				"single_ro_group_id":       *insGrp.InstanceGroupId,
				"single_ro_group_instance": singleRoGroupInstances,
				"single_ro_group_addr":     singleRoGroupAddrs,
			})
		}
	}

	_ = d.Set("rw_group_instances", rwGroupIns)
	_ = d.Set("rw_group_addr", rwGroupAddr)
	_ = d.Set("ro_group_instances", roGroupIns)
	_ = d.Set("ro_group_addr", roGroupAddr)
	_ = d.Set("single_ro_group_infos", singleRoGroupInfos)

	// sg infos
	_ = d.Set("rw_group_sg", []string{})
	_ = d.Set("ro_group_sg", []string{})
	_ = d.Set("single_ro_group_sg", []string{})
	if rwGroupId != "" {
		sgs, err := cynosdbService.DescribeInsGrpSecurityGroups(ctx, rwGroupId)
		if err != nil {
			return err
		}

		if sgs != nil {
			sgIds := make([]*string, 0, len(sgs.Response.Groups))
			for _, item := range sgs.Response.Groups {
				sgIds = append(sgIds, item.SecurityGroupId)
			}
			_ = d.Set("rw_group_sg", sgIds)
		}
	}

	if roGroupId != "" {
		sgs, err := cynosdbService.DescribeInsGrpSecurityGroups(ctx, roGroupId)
		if err != nil {
			return err
		}

		if sgs != nil {
			sgIds := make([]*string, 0, len(sgs.Response.Groups))
			for _, item := range sgs.Response.Groups {
				sgIds = append(sgIds, item.SecurityGroupId)
			}
			_ = d.Set("ro_group_sg", sgIds)
		}
	}

	if len(singleRoGroupIns) > 0 {
		sgIds := make([]*string, 0)
		for _, item := range singleRoGroupIns {
			sgs, err := cynosdbService.DescribeInsGrpSecurityGroups(ctx, item)
			if err != nil {
				return err
			}

			if sgs != nil {
				for _, item := range sgs.Response.Groups {
					sgIds = append(sgIds, item.SecurityGroupId)
				}
			}

			// only get the first one
			break
		}

		if len(sgIds) > 0 {
			_ = d.Set("single_ro_group_sg", sgIds)
		}
	}

	isServerlessPaused := *item.DbMode == CYNOSDB_SERVERLESS && *item.ServerlessStatus == "pause"
	if !isServerlessPaused {
		currentParamMap := make(map[string]*cynosdb.ParamInfo)
		params, err := cynosdbService.DescribeClusterParams(ctx, id)
		if err != nil {
			return err
		}

		for _, param := range params {
			currentParamMap[*param.ParamName] = param
		}

		resultParamItems := make([]map[string]string, 0)
		if v, ok := d.GetOk("param_items"); ok {
			paramItems := v.([]interface{})
			for _, paramItem := range paramItems {
				item := paramItem.(map[string]interface{})
				name := item["name"].(string)
				oldValue := item["old_value"].(string)
				currentParamItem := make(map[string]string)
				currentParamItem["name"] = name
				if currentParamMap[name] != nil && currentParamMap[name].CurrentValue != nil {
					currentParamItem["current_value"] = *currentParamMap[name].CurrentValue
				}

				if oldValue != "" {
					currentParamItem["old_value"] = oldValue
				}

				resultParamItems = append(resultParamItems, currentParamItem)
			}
		}

		_ = d.Set("param_items", resultParamItems)
	}

	if v, ok := d.GetOkExists("force_delete"); ok {
		_ = d.Set("force_delete", v)
	} else {
		_ = d.Set("force_delete", false)
	}

	if cluster.CynosVersion != nil {
		_ = d.Set("cynos_version", cluster.CynosVersion)
	}

	return nil
}

func resourceTencentCloudCynosdbClusterV2Update(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cynosdb_cluster_v2.update")()

	var (
		logId          = tccommon.GetLogId(tccommon.ContextNil)
		ctx            = context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
		client         = meta.(tccommon.ProviderMeta).GetAPIV3Conn()
		cynosdbService = CynosdbService{client: client}
		tagService     = svctag.NewTagService(client)
		region         = client.Region
		clusterId      = d.Id()
		instanceId     = d.Get("instance_id").(string)
	)

	immutableArgs := []string{
		"db_mode",
		"min_cpu",
		"max_cpu",
		"auto_pause",
		"auto_pause_delay",
		"prarm_template_id",
		"param_template_id",
		"auto_voucher",
	}

	for _, a := range immutableArgs {
		if d.HasChange(a) {
			return fmt.Errorf("argument %s cannot be modified", a)
		}
	}

	d.Partial(true)

	if d.HasChange("instance_cpu_core") || d.HasChange("instance_memory_size") {
		cpu := int64(d.Get("instance_cpu_core").(int))
		memory := int64(d.Get("instance_memory_size").(int))
		var autoVoucher *int64
		if v, ok := d.GetOkExists("auto_voucher"); ok {
			autoVoucher = helper.IntInt64(v.(int))
		}
		err := cynosdbService.UpgradeInstanceWithAutoVoucher(ctx, instanceId, cpu, memory, autoVoucher)
		if err != nil {
			return err
		}

		errUpdate := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			_, infos, has, e := cynosdbService.DescribeInstanceById(ctx, instanceId)
			if e != nil {
				return resource.NonRetryableError(e)
			}

			if !has {
				return resource.NonRetryableError(fmt.Errorf("[CRITAL]%s updating cynosdb cluster instance failed, instance doesn't exist", logId))
			}

			cpuReal := *infos.Cpu
			memReal := *infos.Memory
			if cpu != cpuReal || memory != memReal {
				return resource.RetryableError(fmt.Errorf("[CRITAL] updating cynosdb instance, current cpu and memory values: %d, %d, waiting for them becoming new value: %d, %d", cpuReal, memReal, cpu, memory))
			}

			return nil
		})

		if errUpdate != nil {
			return errUpdate
		}
	}

	if d.HasChange("instance_maintain_weekdays") || d.HasChange("instance_maintain_start_time") || d.HasChange("instance_maintain_duration") {
		weekdays := d.Get("instance_maintain_weekdays").(*schema.Set).List()
		reqWeekdays := make([]*string, 0, len(weekdays))
		for _, v := range weekdays {
			reqWeekdays = append(reqWeekdays, helper.String(v.(string)))
		}

		startTime := int64(d.Get("instance_maintain_start_time").(int))
		duration := int64(d.Get("instance_maintain_duration").(int))
		err := cynosdbService.ModifyMaintainPeriodConfig(ctx, instanceId, startTime, duration, reqWeekdays)
		if err != nil {
			return err
		}
	}

	// update param
	if d.HasChange("param_items") {
		_, _, has, e := cynosdbService.DescribeClusterById(ctx, clusterId)
		if e != nil {
			return e
		}

		if !has {
			return fmt.Errorf("[CRITAL]%s updating cynosdb cluster instance failed, instance doesn't exist", logId)
		}

		o, n := d.GetChange("param_items")
		oldParams := o.([]interface{})
		newParams := n.([]interface{})

		if len(oldParams) > len(newParams) {
			return fmt.Errorf("`param_items` dosen't support remove for now")
		}

		currentChangeParamMap := make(map[string]*cynosdb.ParamInfo)
		params, err := cynosdbService.DescribeClusterParams(ctx, clusterId)
		if err != nil {
			return err
		}

		for _, param := range params {
			if param.ModifiableInfo != nil && param.ModifiableInfo.IsModifiable != nil && *param.ModifiableInfo.IsModifiable == 1 {
				currentChangeParamMap[*param.ParamName] = param
			}
		}

		request := cynosdb.NewModifyClusterParamRequest()
		request.ClusterId = &clusterId
		request.IsInMaintainPeriod = helper.String("no")

		for i := range newParams {
			item := newParams[i].(map[string]interface{})
			name := item["name"].(string)
			if currentChangeParamMap[name] == nil {
				continue
			}

			currVal := item["current_value"].(string)
			param := &cynosdb.ParamItem{
				ParamName:    &name,
				CurrentValue: &currVal,
			}

			if oldVal, ok := item["old_value"].(string); ok {
				param.OldValue = &oldVal
			}

			request.ParamList = append(request.ParamList, param)
		}

		var asyncRequestId string
		err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			aReqId, modifyErr := cynosdbService.ModifyClusterParam(ctx, request)
			if modifyErr != nil {
				err := modifyErr.(*sdkErrors.TencentCloudSDKError)
				if err.Code == "FailedOperation.OperationFailedError" {
					return resource.RetryableError(err)
				}

				return resource.NonRetryableError(err)
			}

			asyncRequestId = aReqId
			return nil
		})

		if err != nil {
			return err
		}

		// wait
		asyncRequestIdInt := helper.StrToInt64(asyncRequestId)
		err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			resp, e := cynosdbService.DescribeFlow(ctx, asyncRequestIdInt)
			if e != nil {
				return resource.NonRetryableError(e)
			}

			if resp {
				return nil
			}

			return resource.RetryableError(fmt.Errorf("waiting for cynosdb cluster param updating"))
		})

		if err != nil {
			return err
		}
	}

	if d.HasChange("sync_way") || d.HasChange("semi_sync_timeout") {
		request := cynosdb.NewModifyClusterSlaveZoneRequest()
		if v, ok := d.GetOk("slave_zone"); ok {
			request.OldSlaveZone = helper.String(v.(string))
			request.NewSlaveZone = helper.String(v.(string))
		}

		if v, ok := d.GetOk("sync_way"); ok {
			request.BinlogSyncWay = helper.String(v.(string))
		}

		if v, ok := d.GetOkExists("semi_sync_timeout"); ok {
			request.SemiSyncTimeout = helper.IntInt64(v.(int))
		}

		var flowId int64
		request.ClusterId = helper.String(clusterId)
		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			response, err := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCynosdbClient().ModifyClusterSlaveZone(request)
			if err != nil {
				return tccommon.RetryError(err)
			}

			if response == nil || response.Response == nil || response.Response.FlowId == nil {
				return resource.NonRetryableError(fmt.Errorf("Modify cluster slave zone failed, response is nil."))
			}

			flowId = *response.Response.FlowId
			return nil
		})

		if err != nil {
			return err
		}

		service := CynosdbService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}
		err = resource.Retry(6*tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ok, err := service.DescribeFlow(ctx, flowId)
			if err != nil {
				if _, ok := err.(*sdkErrors.TencentCloudSDKError); !ok {
					return resource.RetryableError(err)
				} else {
					return resource.NonRetryableError(err)
				}
			}

			if ok {
				return nil
			} else {
				return resource.RetryableError(fmt.Errorf("update cynosdb slave_zone is processing"))
			}
		})

		if err != nil {
			return err
		}
	}

	// update slave_zone
	if d.HasChange("slave_zone") {
		oldValue, newValue := d.GetChange("slave_zone")
		oldSlaveZone := oldValue.(string)
		newSlaveZone := newValue.(string)
		var flowId int64
		// add slave_zone
		if oldSlaveZone == "" && newSlaveZone != "" {
			request := cynosdb.NewAddClusterSlaveZoneRequest()
			request.ClusterId = helper.String(clusterId)
			request.SlaveZone = helper.String(newSlaveZone)
			err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
				response, err := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCynosdbClient().AddClusterSlaveZone(request)
				if err != nil {
					return tccommon.RetryError(err)
				}

				flowId = *response.Response.FlowId
				return nil
			})

			if err != nil {
				return err
			}
		} else if oldSlaveZone != "" && newSlaveZone == "" {
			// del slave_zone
			request := cynosdb.NewRemoveClusterSlaveZoneRequest()
			request.ClusterId = helper.String(clusterId)
			request.SlaveZone = helper.String(oldSlaveZone)
			err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
				response, err := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCynosdbClient().RemoveClusterSlaveZone(request)
				if err != nil {
					return tccommon.RetryError(err)
				}

				flowId = *response.Response.FlowId
				return nil
			})

			if err != nil {
				return err
			}
		} else {
			// update slave_zone
			request := cynosdb.NewModifyClusterSlaveZoneRequest()
			request.ClusterId = helper.String(clusterId)
			request.OldSlaveZone = helper.String(oldSlaveZone)
			request.NewSlaveZone = helper.String(newSlaveZone)
			err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
				response, err := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCynosdbClient().ModifyClusterSlaveZone(request)
				if err != nil {
					return tccommon.RetryError(err)
				}

				flowId = *response.Response.FlowId
				return nil
			})

			if err != nil {
				return err
			}
		}

		service := CynosdbService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}
		err := resource.Retry(6*tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ok, err := service.DescribeFlow(ctx, flowId)
			if err != nil {
				if _, ok := err.(*sdkErrors.TencentCloudSDKError); !ok {
					return resource.RetryableError(err)
				} else {
					return resource.NonRetryableError(err)
				}
			}

			if ok {
				return nil
			} else {
				return resource.RetryableError(fmt.Errorf("update cynosdb slave_zone is processing"))
			}
		})

		if err != nil {
			return err
		}
	}

	// update root pwd
	if d.HasChange("password") {
		request := cynosdb.NewResetAccountPasswordRequest()
		request.ClusterId = helper.String(clusterId)
		request.AccountName = helper.String("root")
		request.AccountPassword = helper.String(d.Get("password").(string))
		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			_, err := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCynosdbClient().ResetAccountPassword(request)
			if err != nil {
				return tccommon.RetryError(err)
			}

			return nil
		})

		if err != nil {
			return err
		}
	}

	// update storage_pay_mode (only support transfer from prepaid(1) to postpaid(0))
	if d.HasChange("storage_pay_mode") {
		oldPayMode, newPayMode := d.GetChange("storage_pay_mode")
		if oldPayMode.(int) != 1 || newPayMode.(int) != 0 {
			return fmt.Errorf("storage_pay_mode only supports transfer from prepaid(1) to postpaid(0)")
		}

		dealNames, err := cynosdbService.TransferStoragePrepayToPostpay(ctx, clusterId)
		if err != nil {
			return err
		}
		if len(dealNames) < 1 {
			return fmt.Errorf("TransferStoragePrepayToPostpay response DealNames is empty, cynosdb cluster id=%s", clusterId)
		}

		dealName := dealNames[0]
		dealReq := cynosdb.NewDescribeResourcesByDealNameRequest()
		dealReq.DealName = dealName
		err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(dealReq.GetAction())
			dealRes, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseCynosdbClient().DescribeResourcesByDealName(dealReq)
			if e != nil {
				log.Printf("[CRITAL]%s api[%s] fail, reason:%s", logId, dealReq.GetAction(), e.Error())
				if sdkErr, ok := e.(*sdkErrors.TencentCloudSDKError); ok {
					if sdkErr.Code == "InvalidParameterValue.DealNameNotFound" {
						return resource.RetryableError(fmt.Errorf("DealName[%s] Not Found, retry... reason: %s", *dealName, e.Error()))
					}
				}
				return tccommon.RetryError(e)
			}
			if dealRes == nil || dealRes.Response == nil || len(dealRes.Response.BillingResourceInfos) < 1 {
				return resource.RetryableError(fmt.Errorf("waiting for storage pay mode transfer, cynosdb cluster id=%s DealName[%s]", clusterId, *dealName))
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	// update tags
	if d.HasChange("tags") {
		oldTags, newTags := d.GetChange("tags")
		replaceTags, deleteTags := svctag.DiffTags(oldTags.(map[string]interface{}), newTags.(map[string]interface{}))
		resourceName := tccommon.BuildTagResourceName("cynosdb", "instance", region, clusterId)
		if err := tagService.ModifyTags(ctx, resourceName, replaceTags, deleteTags); err != nil {
			return err
		}
		//internal version: replace waitTag begin, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
		//internal version: replace waitTag end, please do not modify this annotation and refrain from inserting any code between the beginning and end lines of the annotation.
	}

	// open ro group(only support open)
	if d.HasChange("open_ro_group") {
		if v, ok := d.GetOkExists("open_ro_group"); ok {
			openRoGroupFlag := v.(bool)
			if openRoGroupFlag {
				flowId, err := cynosdbService.OpenClusterReadOnlyInstanceGroupAccess(ctx, clusterId, helper.IntToStr(d.Get("port").(int)), nil)
				if err != nil {
					return err
				}

				// wait
				err = resource.Retry(5*tccommon.ReadRetryTimeout, func() *resource.RetryError {
					resp, e := cynosdbService.DescribeFlow(ctx, flowId)
					if e != nil {
						return resource.NonRetryableError(e)
					}

					if resp {
						return nil
					}

					return resource.RetryableError(fmt.Errorf("waiting for cynosdb cluster read only instance group access"))
				})

				if err != nil {
					return err
				}

				// instance group infos
				insGrps, err := cynosdbService.DescribeClusterInstanceGrps(ctx, clusterId)
				if err != nil {
					return err
				}

				var roGroupId string
				for _, insGrp := range insGrps.Response.InstanceGroupInfoList {
					if *insGrp.Type == CYNOSDB_INSGRP_RO {
						roGroupId = *insGrp.InstanceGroupId
						_ = d.Set("ro_group_id", roGroupId)
						break
					}
				}
			} else {
				return fmt.Errorf("close ro group is not supported")
			}
		}
	}

	// update sg
	if d.HasChange("rw_group_sg") {
		v := d.Get("rw_group_sg").([]interface{})
		vv := make([]*string, 0, len(v))
		for _, item := range v {
			vv = append(vv, helper.String(item.(string)))
		}

		if err := cynosdbService.ModifyInsGrpSecurityGroups(ctx, d.Get("rw_group_id").(string), d.Get("available_zone").(string), vv); err != nil {
			return err
		}
	}

	if d.HasChange("ro_group_sg") {
		v := d.Get("ro_group_sg").([]interface{})
		vv := make([]*string, 0, len(v))
		for _, item := range v {
			vv = append(vv, helper.String(item.(string)))
		}

		if roGroupId := d.Get("ro_group_id").(string); roGroupId != "" {
			err := cynosdbService.ModifyInsGrpSecurityGroups(ctx, roGroupId, d.Get("available_zone").(string), vv)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("ro group id is empty, please open ro group first")
		}
	}

	if d.HasChange("single_ro_group_sg") {
		v := d.Get("single_ro_group_sg").([]interface{})
		vv := make([]*string, 0, len(v))
		for _, item := range v {
			vv = append(vv, helper.String(item.(string)))
		}

		if infos, ok := d.Get("single_ro_group_infos").(*schema.Set); ok {
			for _, info := range infos.List() {
				m, ok := info.(map[string]interface{})
				if !ok {
					continue
				}
				singleRoGroupId, _ := m["single_ro_group_id"].(string)
				if singleRoGroupId == "" {
					continue
				}
				if err := cynosdbService.ModifyInsGrpSecurityGroups(ctx, singleRoGroupId, d.Get("available_zone").(string), vv); err != nil {
					return err
				}
			}
		}
	}

	// update serverless status
	if d.HasChange("serverless_status_flag") {
		resume := d.Get("serverless_status_flag").(string) == "resume"
		err := cynosdbService.SwitchServerlessCluster(ctx, clusterId, resume)
		if err != nil {
			return err
		}
	}

	// update renew_flag
	if d.HasChange("auto_renew_flag") {
		autoRenewFlag := int64(d.Get("auto_renew_flag").(int))
		err := cynosdbService.SetRenewFlag(ctx, clusterId, autoRenewFlag)
		if err != nil {
			return err
		}
	}

	// update cluster_name
	if d.HasChange("cluster_name") {
		clusterName := d.Get("cluster_name").(string)
		err := cynosdbService.ModifyClusterName(ctx, clusterId, clusterName)
		if err != nil {
			return err
		}
	}

	// update instance_name
	if d.HasChange("instance_name") {
		instanceName := d.Get("instance_name").(string)
		err := cynosdbService.ModifyInstanceName(ctx, instanceId, instanceName)
		if err != nil {
			return err
		}
	}

	// update storage_limit
	if d.HasChange("storage_limit") {
		oldStorageLimit, newStorageLimit := d.GetChange("storage_limit")
		err := cynosdbService.ModifyClusterStorage(ctx, clusterId, int64(newStorageLimit.(int)), int64(oldStorageLimit.(int)))
		if err != nil {
			return err
		}
	}

	// update vpc
	if d.HasChange("vpc_id") || d.HasChange("subnet_id") || d.HasChange("old_ip_reserve_hours") {
		vpcId := d.Get("vpc_id").(string)
		subnetId := d.Get("subnet_id").(string)
		oldIpReserveHours := int64(d.Get("old_ip_reserve_hours").(int))
		err := cynosdbService.SwitchClusterVpc(ctx, clusterId, vpcId, subnetId, oldIpReserveHours)
		if err != nil {
			return err
		}
	}

	if d.HasChange("cynos_version") {
		cynosVersion := d.Get("cynos_version").(string)
		flowId, err := cynosdbService.UpgradeClusterVersion(ctx, clusterId, cynosVersion)
		if err != nil {
			return err
		}

		service := CynosdbService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}
		err = resource.Retry(6*tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ok, err := service.DescribeFlow(ctx, flowId)
			if err != nil {
				if _, ok := err.(*sdkErrors.TencentCloudSDKError); !ok {
					return resource.RetryableError(err)
				} else {
					return resource.NonRetryableError(err)
				}
			}

			if ok {
				return nil
			} else {
				return resource.RetryableError(fmt.Errorf("update cynosdb cynos_version is processing"))
			}
		})

		if err != nil {
			return err
		}
	}

	d.Partial(false)

	return resourceTencentCloudCynosdbClusterV2Read(d, meta)
}

func resourceTencentCloudCynosdbClusterV2Delete(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cynosdb_cluster_v2.delete")()

	var (
		logId          = tccommon.GetLogId(tccommon.ContextNil)
		ctx            = context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
		cynosdbService = CynosdbService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}
		clusterID      = d.Id()
		err            error
	)

	forceDelete := d.Get("force_delete").(bool)
	_, err = cynosdbService.IsolateCluster(ctx, clusterID)
	if err != nil {
		return err
	}

	conf := tccommon.BuildStateChangeConf([]string{}, []string{"isolated"}, 2*tccommon.ReadRetryTimeout, time.Second, cynosdbService.CynosdbInstanceIsolateStateRefreshFunc(d.Id(), []string{}))
	if _, e := conf.WaitForState(); e != nil {
		return e
	}

	if forceDelete {
		if err = cynosdbService.OfflineCluster(ctx, clusterID); err != nil {
			return err
		}

		conf := tccommon.BuildStateChangeConf([]string{}, []string{"offlined"}, 2*tccommon.ReadRetryTimeout, time.Second, cynosdbService.CynosdbInstanceOfflineStateRefreshFunc(d.Id(), []string{}))
		if _, e := conf.WaitForState(); e != nil {
			if ee, ok := e.(*sdkErrors.TencentCloudSDKError); ok {
				if ee.Message == "record not found" {
					return nil
				}
			}

			return e
		}
	}

	return nil
}
