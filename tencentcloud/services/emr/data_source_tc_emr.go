package emr

import (
	"context"
	"log"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	emr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/emr/v20190103"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/helper"
)

func DataSourceTencentCloudEmr() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceTencentCloudEmrRead,

		Schema: map[string]*schema.Schema{
			"display_strategy": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Cluster filter strategy. Valid values: clusterList (clusters other than destroyed), monitorManage (clusters other than destroyed, creating and creation failed), cloudHardwareManage/componentManage (reserved values, same as monitorManage).",
			},
			"instance_ids": {
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "Query by one or more instance IDs. Instance ID format: emr-xxxxxxxx.",
			},
			"project_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Project ID. Default value is 0, representing the default project. Set to -1 to query clusters under all projects.",
			},
			"order_field": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Sort field. Valid values: clusterId (sort by instance ID), addTime (sort by instance creation time), status (sort by instance status code).",
			},
			"asc": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Sort order. Valid values: 0 (descending), 1 (ascending). Default value is 0.",
			},
			"result_output_file": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Used to save results.",
			},
			"clusters": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "A list of clusters will be exported and its every element contains the following attributes:",
				Elem: &schema.Resource{
					Schema: emrDataSourceClusterSchema(),
				},
			},
		},
	}
}

func emrDataSourceClusterSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"id": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "ID of instance.",
		},
		"cluster_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Cluster ID of instance.",
		},
		"ftitle": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Title of instance.",
		},
		"cluster_name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Cluster name of instance.",
		},
		"region_id": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Region ID of instance.",
		},
		"zone_id": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Zone ID of instance.",
		},
		"app_id": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "User APPID.",
		},
		"uin": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "User UIN.",
		},
		"project_id": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Project ID of instance.",
		},
		"vpc_id": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Cluster VPC ID.",
		},
		"subnet_id": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Subnet ID.",
		},
		"status": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Status code of instance. 2: running; 3: creating; 4: scaling out; 5: adding router nodes; 6: installing components; 7: executing commands; 8: restarting services; 9: entering maintenance; 10: service suspended; 11: exiting maintenance; 12: exiting suspension; 13: distributing configurations; 14: destroying cluster; 15: destroying core nodes; 16: destroying task nodes; 17: destroying router nodes; 18: changing webproxy password; 19: isolating cluster; 20: cluster flushing; 21: cluster recycling; 22: waiting for configuration change; 23: cluster isolated; 24: scaling in nodes; 33: waiting for refund; 34: refunded; 301: creation failed; 302: scaling out failed.",
		},
		"add_time": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Add time of instance.",
		},
		"run_time": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Running time of instance.",
		},
		"config": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Cluster product configuration information. It is deprecated, use `config_detail` instead.",
			Elem: &schema.Resource{
				Schema: emrDataSourceProductConfigSchema(),
			},
		},
		"master_ip": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Master node public IP of instance.",
		},
		"emr_version": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "EMR version.",
		},
		"charge_type": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Charge type of instance.",
		},
		"trade_version": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Trade version.",
		},
		"resource_order_id": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Resource order ID.",
		},
		"is_trade_cluster": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Whether it is a billed cluster.",
		},
		"alarm_info": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Cluster error status alarm information.",
		},
		"is_woodpecker_cluster": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Whether the new architecture is used.",
		},
		"meta_db": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Metadata database information.",
		},
		"tags": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Tag information.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"tag_key": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "Tag key.",
					},
					"tag_value": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "Tag value.",
					},
				},
			},
		},
		"hive_meta_db": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Hive metadata information.",
		},
		"service_class": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Cluster type: EMR, CLICKHOUSE, DRUID.",
		},
		"alias_info": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Serialized aliases of all cluster nodes.",
		},
		"product_id": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Cluster version ID.",
		},
		"zone": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Zone of instance.",
		},
		"scene_name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Scene name.",
		},
		"scene_service_class": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Scene cluster type.",
		},
		"scene_emr_version": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Scene EMR version.",
		},
		"display_name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Scene display name.",
		},
		"vpc_name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "VPC name.",
		},
		"subnet_name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Subnet name.",
		},
		"cluster_external_service_info": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Cluster dependency information.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"depend_type": {
						Type:        schema.TypeInt,
						Computed:    true,
						Description: "Dependency type. 0: depended on by other clusters; 1: depends on other clusters.",
					},
					"service": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "Shared service.",
					},
					"cluster_id": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "Shared cluster ID.",
					},
					"cluster_status": {
						Type:        schema.TypeInt,
						Computed:    true,
						Description: "Shared cluster status.",
					},
				},
			},
		},
		"uniq_vpc_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Cluster VPC ID in string format.",
		},
		"uniq_subnet_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Subnet ID in string format.",
		},
		"topology_info_list": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Node topology information.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"zone_id": {
						Type:        schema.TypeInt,
						Computed:    true,
						Description: "Availability zone ID.",
					},
					"zone": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "Availability zone information.",
					},
					"subnet_info_list": {
						Type:        schema.TypeList,
						Computed:    true,
						Description: "Subnet information.",
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{
								"subnet_id": {
									Type:        schema.TypeString,
									Computed:    true,
									Description: "Subnet ID.",
								},
								"subnet_name": {
									Type:        schema.TypeString,
									Computed:    true,
									Description: "Subnet name.",
								},
							},
						},
					},
					"node_info_list": {
						Type:        schema.TypeList,
						Computed:    true,
						Description: "Node information.",
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{
								"node_type": {
									Type:        schema.TypeString,
									Computed:    true,
									Description: "Node type: Master, Core, Task, Router, Common.",
								},
								"node_size": {
									Type:        schema.TypeInt,
									Computed:    true,
									Description: "Number of nodes.",
								},
							},
						},
					},
				},
			},
		},
		"is_multi_zone_cluster": {
			Type:        schema.TypeBool,
			Computed:    true,
			Description: "Whether it is a multi-AZ cluster.",
		},
		"is_cvm_replace": {
			Type:        schema.TypeBool,
			Computed:    true,
			Description: "Whether automatic compensation for abnormal nodes is enabled.",
		},
		"cluster_title": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Cluster title.",
		},
		"config_detail": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Cluster product configuration detail.",
			Elem: &schema.Resource{
				Schema: emrDataSourceProductConfigSchema(),
			},
		},
		"bind_file_system_num": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Number of file systems bound to the cluster.",
		},
		"cluster_relation_info_list": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "RSS cluster binding list.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"cluster_type": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "Cluster type.",
					},
					"cluster_id_list": {
						Type:        schema.TypeList,
						Computed:    true,
						Elem:        &schema.Schema{Type: schema.TypeString},
						Description: "Cluster ID list.",
					},
				},
			},
		},
		"redis_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Redis information.",
		},
		"is_io_hung_self_recovery": {
			Type:        schema.TypeBool,
			Computed:    true,
			Description: "Whether IO hang self-recovery is enabled.",
		},
		"meta_db_group_info": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Metadata database group information.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"meta_data_jdbc_url": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "JDBC connection of the custom MetaDB.",
					},
					"meta_data_user": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "Username of the custom MetaDB.",
					},
					"meta_data_pass": {
						Type:        schema.TypeString,
						Computed:    true,
						Sensitive:   true,
						Description: "Password of the custom MetaDB.",
					},
					"meta_type": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "Hive shared meta DB type. EMR_DEFAULT_META: created by the cluster by default; EMR_EXIST_META: use the specified EMR-MetaDB; USER_CUSTOM_META: use a custom MetaDB.",
					},
					"unify_meta_instance_id": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "EMR-MetaDB instance ID.",
					},
					"components": {
						Type:        schema.TypeList,
						Computed:    true,
						Elem:        &schema.Schema{Type: schema.TypeString},
						Description: "Components using the MetaDB.",
					},
					"default_meta_version": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "MetaDB version.",
					},
					"link_instance_id": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "CDB instance ID.",
					},
				},
			},
		},
	}
}

func emrDataSourceProductConfigSchema() map[string]*schema.Schema {
	resourceSchema := func() *schema.Resource {
		return &schema.Resource{
			Schema: emrDataSourceResourceSchema(),
		}
	}

	return map[string]*schema.Schema{
		"soft_info": {
			Type:        schema.TypeList,
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
			Description: "Software information.",
		},
		"master_node_size": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Number of master nodes.",
		},
		"core_node_size": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Number of core nodes.",
		},
		"task_node_size": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Number of task nodes.",
		},
		"com_node_size": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Number of common nodes.",
		},
		"master_resource": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Master node resource.",
			Elem:        resourceSchema(),
		},
		"core_resource": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Core node resource.",
			Elem:        resourceSchema(),
		},
		"task_resource": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Task node resource.",
			Elem:        resourceSchema(),
		},
		"com_resource": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Common node resource.",
			Elem:        resourceSchema(),
		},
		"on_cos": {
			Type:        schema.TypeBool,
			Computed:    true,
			Description: "Whether COS is used.",
		},
		"charge_type": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Charge type.",
		},
		"router_node_size": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Number of router nodes.",
		},
		"support_ha": {
			Type:        schema.TypeBool,
			Computed:    true,
			Description: "Whether HA is supported.",
		},
		"security_on": {
			Type:        schema.TypeBool,
			Computed:    true,
			Description: "Whether security mode is enabled.",
		},
		"security_group": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Initial security group ID of the cluster.",
		},
		"cbs_encrypt": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Whether CBS encryption is enabled.",
		},
		"application_role": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Custom application role.",
		},
		"security_groups": {
			Type:        schema.TypeList,
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
			Description: "Security group IDs.",
		},
		"public_key_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "SSH key ID.",
		},
	}
}

func emrDataSourceResourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"spec": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Specification.",
		},
		"spec_name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Specification name.",
		},
		"storage_type": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Disk type.",
		},
		"disk_type": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Disk type.",
		},
		"root_size": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "System disk size.",
		},
		"mem_size": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Memory size.",
		},
		"cpu": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Number of CPU cores.",
		},
		"disk_size": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "Disk size.",
		},
		"instance_type": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Instance type.",
		},
	}
}

func dataSourceTencentCloudEmrRead(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("data_source.tencentcloud_emr.read")()

	var (
		logId     = tccommon.GetLogId(tccommon.ContextNil)
		ctx       = context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
		emrServer = EMRService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}
	)

	filters := map[string]interface{}{}
	if v, ok := d.GetOk("display_strategy"); ok {
		filters["display_strategy"] = v.(string)
	}

	if v, ok := d.GetOk("instance_ids"); ok {
		filters["instance_ids"] = v.([]interface{})
	}

	if v, ok := d.GetOk("project_id"); ok {
		filters["project_id"] = v.(int)
	}

	if v, ok := d.GetOk("order_field"); ok {
		filters["order_field"] = v.(string)
	}

	if v, ok := d.GetOk("asc"); ok {
		filters["asc"] = v.(int)
	}

	clusters, err := emrServer.DescribeInstances(ctx, filters)
	if err != nil {
		return err
	}

	emrInstances := make([]map[string]interface{}, 0, len(clusters))
	ids := make([]string, 0, len(clusters))
	for _, cluster := range clusters {
		if cluster == nil {
			continue
		}

		emrInstances = append(emrInstances, flattenEmrClusterInstances(cluster))
		ids = append(ids, string(rune(helper.PInt64(cluster.Id))))
	}

	d.SetId(helper.DataResourceIdsHash(ids))

	if err := d.Set("clusters", emrInstances); err != nil {
		log.Printf("[CRITAL]%s provider set cluster list fail, reason:%s\n ", logId, err.Error())
		return err
	}

	output, ok := d.GetOk("result_output_file")
	if ok && output.(string) != "" {
		if err := tccommon.WriteToFile(output.(string), emrInstances); err != nil {
			return err
		}
	}

	return nil
}

func flattenEmrClusterInstances(cluster *emr.ClusterInstancesInfo) map[string]interface{} {
	return map[string]interface{}{
		"id":                            helper.PInt64(cluster.Id),
		"cluster_id":                    helper.PString(cluster.ClusterId),
		"ftitle":                        helper.PString(cluster.Ftitle),
		"cluster_name":                  helper.PString(cluster.ClusterName),
		"region_id":                     helper.PInt64(cluster.RegionId),
		"zone_id":                       helper.PInt64(cluster.ZoneId),
		"app_id":                        helper.PInt64(cluster.AppId),
		"uin":                           helper.PString(cluster.Uin),
		"project_id":                    helper.PInt64(cluster.ProjectId),
		"vpc_id":                        helper.PInt64(cluster.VpcId),
		"subnet_id":                     helper.PInt64(cluster.SubnetId),
		"status":                        helper.PInt64(cluster.Status),
		"add_time":                      helper.PString(cluster.AddTime),
		"run_time":                      helper.PString(cluster.RunTime),
		"config":                        flattenEmrProductConfigOutter(cluster.Config),
		"master_ip":                     helper.PString(cluster.MasterIp),
		"emr_version":                   helper.PString(cluster.EmrVersion),
		"charge_type":                   helper.PInt64(cluster.ChargeType),
		"trade_version":                 helper.PInt64(cluster.TradeVersion),
		"resource_order_id":             helper.PInt64(cluster.ResourceOrderId),
		"is_trade_cluster":              helper.PInt64(cluster.IsTradeCluster),
		"alarm_info":                    helper.PString(cluster.AlarmInfo),
		"is_woodpecker_cluster":         helper.PInt64(cluster.IsWoodpeckerCluster),
		"meta_db":                       helper.PString(cluster.MetaDb),
		"tags":                          flattenEmrTags(cluster.Tags),
		"hive_meta_db":                  helper.PString(cluster.HiveMetaDb),
		"service_class":                 helper.PString(cluster.ServiceClass),
		"alias_info":                    helper.PString(cluster.AliasInfo),
		"product_id":                    helper.PInt64(cluster.ProductId),
		"zone":                          helper.PString(cluster.Zone),
		"scene_name":                    helper.PString(cluster.SceneName),
		"scene_service_class":           helper.PString(cluster.SceneServiceClass),
		"scene_emr_version":             helper.PString(cluster.SceneEmrVersion),
		"display_name":                  helper.PString(cluster.DisplayName),
		"vpc_name":                      helper.PString(cluster.VpcName),
		"subnet_name":                   helper.PString(cluster.SubnetName),
		"cluster_external_service_info": flattenEmrClusterExternalServiceInfo(cluster.ClusterExternalServiceInfo),
		"uniq_vpc_id":                   helper.PString(cluster.UniqVpcId),
		"uniq_subnet_id":                helper.PString(cluster.UniqSubnetId),
		"topology_info_list":            flattenEmrTopologyInfoList(cluster.TopologyInfoList),
		"is_multi_zone_cluster":         helper.PBool(cluster.IsMultiZoneCluster),
		"is_cvm_replace":                helper.PBool(cluster.IsCvmReplace),
		"cluster_title":                 helper.PString(cluster.ClusterTitle),
		"config_detail":                 flattenEmrProductConfigDetail(cluster.ConfigDetail),
		"bind_file_system_num":          helper.PInt64(cluster.BindFileSystemNum),
		"cluster_relation_info_list":    flattenEmrClusterRelationInfoList(cluster.ClusterRelationInfoList),
		"redis_id":                      helper.PString(cluster.RedisId),
		"is_io_hung_self_recovery":      helper.PBool(cluster.IsIOHungSelfRecovery),
		"meta_db_group_info":            flattenEmrMetaDBGroupInfoList(cluster.MetaDBGroupInfo),
	}
}

func flattenEmrStringList(values []*string) []interface{} {
	result := make([]interface{}, 0, len(values))
	for _, value := range values {
		if value != nil {
			result = append(result, *value)
		}
	}
	return result
}

func flattenEmrTags(tags []*emr.Tag) []interface{} {
	result := make([]interface{}, 0, len(tags))
	for _, tag := range tags {
		if tag == nil {
			continue
		}
		result = append(result, map[string]interface{}{
			"tag_key":   helper.PString(tag.TagKey),
			"tag_value": helper.PString(tag.TagValue),
		})
	}
	return result
}

func flattenEmrClusterExternalServiceInfo(items []*emr.ClusterExternalServiceInfo) []interface{} {
	result := make([]interface{}, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		result = append(result, map[string]interface{}{
			"depend_type":    helper.PInt64(item.DependType),
			"service":        helper.PString(item.Service),
			"cluster_id":     helper.PString(item.ClusterId),
			"cluster_status": helper.PInt64(item.ClusterStatus),
		})
	}
	return result
}

func flattenEmrTopologyInfoList(items []*emr.TopologyInfo) []interface{} {
	result := make([]interface{}, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}

		subnetInfoList := make([]interface{}, 0, len(item.SubnetInfoList))
		for _, subnet := range item.SubnetInfoList {
			if subnet == nil {
				continue
			}
			subnetInfoList = append(subnetInfoList, map[string]interface{}{
				"subnet_id":   helper.PString(subnet.SubnetId),
				"subnet_name": helper.PString(subnet.SubnetName),
			})
		}

		nodeInfoList := make([]interface{}, 0, len(item.NodeInfoList))
		for _, node := range item.NodeInfoList {
			if node == nil {
				continue
			}
			nodeInfoList = append(nodeInfoList, map[string]interface{}{
				"node_type": helper.PString(node.NodeType),
				"node_size": int(helper.PUint64(node.NodeSize)),
			})
		}

		result = append(result, map[string]interface{}{
			"zone_id":          helper.PInt64(item.ZoneId),
			"zone":             helper.PString(item.Zone),
			"subnet_info_list": subnetInfoList,
			"node_info_list":   nodeInfoList,
		})
	}
	return result
}

func flattenEmrClusterRelationInfoList(items []*emr.ClusterRelationMeta) []interface{} {
	result := make([]interface{}, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		result = append(result, map[string]interface{}{
			"cluster_type":    helper.PString(item.ClusterType),
			"cluster_id_list": flattenEmrStringList(item.ClusterIdList),
		})
	}
	return result
}

func flattenEmrMetaDBGroupInfoList(items []*emr.CustomMetaDBInfo) []interface{} {
	result := make([]interface{}, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		result = append(result, map[string]interface{}{
			"meta_data_jdbc_url":     helper.PString(item.MetaDataJdbcUrl),
			"meta_data_user":         helper.PString(item.MetaDataUser),
			"meta_data_pass":         helper.PString(item.MetaDataPass),
			"meta_type":              helper.PString(item.MetaType),
			"unify_meta_instance_id": helper.PString(item.UnifyMetaInstanceId),
			"components":             flattenEmrStringList(item.Components),
			"default_meta_version":   helper.PString(item.DefaultMetaVersion),
			"link_instance_id":       helper.PString(item.LinkInstanceId),
		})
	}
	return result
}

func flattenEmrProductConfigOutter(config *emr.EmrProductConfigOutter) []interface{} {
	if config == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			"soft_info":        flattenEmrStringList(config.SoftInfo),
			"master_node_size": helper.PInt64(config.MasterNodeSize),
			"core_node_size":   helper.PInt64(config.CoreNodeSize),
			"task_node_size":   helper.PInt64(config.TaskNodeSize),
			"com_node_size":    helper.PInt64(config.ComNodeSize),
			"master_resource":  flattenEmrOutterResource(config.MasterResource),
			"core_resource":    flattenEmrOutterResource(config.CoreResource),
			"task_resource":    flattenEmrOutterResource(config.TaskResource),
			"com_resource":     flattenEmrOutterResource(config.ComResource),
			"on_cos":           helper.PBool(config.OnCos),
			"charge_type":      helper.PInt64(config.ChargeType),
			"router_node_size": helper.PInt64(config.RouterNodeSize),
			"support_ha":       helper.PBool(config.SupportHA),
			"security_on":      helper.PBool(config.SecurityOn),
			"security_group":   helper.PString(config.SecurityGroup),
			"cbs_encrypt":      helper.PInt64(config.CbsEncrypt),
			"application_role": helper.PString(config.ApplicationRole),
			"security_groups":  flattenEmrStringList(config.SecurityGroups),
			"public_key_id":    helper.PString(config.PublicKeyId),
		},
	}
}

func flattenEmrProductConfigDetail(config *emr.EmrProductConfigDetail) []interface{} {
	if config == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			"soft_info":        flattenEmrStringList(config.SoftInfo),
			"master_node_size": helper.PInt64(config.MasterNodeSize),
			"core_node_size":   helper.PInt64(config.CoreNodeSize),
			"task_node_size":   helper.PInt64(config.TaskNodeSize),
			"com_node_size":    helper.PInt64(config.ComNodeSize),
			"master_resource":  flattenEmrResourceDetail(config.MasterResource),
			"core_resource":    flattenEmrResourceDetail(config.CoreResource),
			"task_resource":    flattenEmrResourceDetail(config.TaskResource),
			"com_resource":     flattenEmrResourceDetail(config.ComResource),
			"on_cos":           helper.PBool(config.OnCos),
			"charge_type":      helper.PInt64(config.ChargeType),
			"router_node_size": helper.PInt64(config.RouterNodeSize),
			"support_ha":       helper.PBool(config.SupportHA),
			"security_on":      helper.PBool(config.SecurityOn),
			"security_group":   helper.PString(config.SecurityGroup),
			"cbs_encrypt":      helper.PInt64(config.CbsEncrypt),
			"application_role": helper.PString(config.ApplicationRole),
			"security_groups":  flattenEmrStringList(config.SecurityGroups),
			"public_key_id":    helper.PString(config.PublicKeyId),
		},
	}
}

func flattenEmrOutterResource(resource *emr.OutterResource) []interface{} {
	if resource == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			"spec":          helper.PString(resource.Spec),
			"spec_name":     helper.PString(resource.SpecName),
			"storage_type":  helper.PInt64(resource.StorageType),
			"disk_type":     helper.PString(resource.DiskType),
			"root_size":     helper.PInt64(resource.RootSize),
			"mem_size":      helper.PInt64(resource.MemSize),
			"cpu":           helper.PInt64(resource.Cpu),
			"disk_size":     helper.PInt64(resource.DiskSize),
			"instance_type": helper.PString(resource.InstanceType),
		},
	}
}

func flattenEmrResourceDetail(resource *emr.ResourceDetail) []interface{} {
	if resource == nil {
		return []interface{}{}
	}
	return []interface{}{
		map[string]interface{}{
			"spec":          helper.PString(resource.Spec),
			"spec_name":     helper.PString(resource.SpecName),
			"storage_type":  helper.PInt64(resource.StorageType),
			"disk_type":     helper.PString(resource.DiskType),
			"root_size":     helper.PInt64(resource.RootSize),
			"mem_size":      helper.PInt64(resource.MemSize),
			"cpu":           helper.PInt64(resource.Cpu),
			"disk_size":     helper.PInt64(resource.DiskSize),
			"instance_type": helper.PString(resource.InstanceType),
		},
	}
}
