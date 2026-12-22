package cls

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	clsv20201016 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cls/v20201016"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/helper"
)

func ResourceTencentCloudClsCloudProductLogTask() *schema.Resource {
	return &schema.Resource{
		DeprecationMessage: "This resource has been deprecated in Terraform TencentCloud provider version 1.81.188. Please use `tencentcloud_cls_cloud_product_log_task_v2` instead.",
		Create:             resourceTencentCloudClsCloudProductLogTaskCreate,
		Read:               resourceTencentCloudClsCloudProductLogTaskRead,
		Update:             resourceTencentCloudClsCloudProductLogTaskUpdate,
		Delete:             resourceTencentCloudClsCloudProductLogTaskDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Instance ID.",
			},

			"assumer_name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Cloud product identifier. Supported products: `APIS`, `BH`, `CDB`, `CDS`, `CFS`, `CLB`, `CSIP`, `CWP`, `DCDB`, `DNSPod`, `EMR`, `HTTPDNS`, `KHL`, `llmsgw`, `MariaDB`, `MDP`, `MongoDB`, `PostgreSQL`, `TCSS`, `TDSQL-C`, `TDStore`, `TencentDB-Redis`, `TEO`, `TokenHub`, `TSE`.",
			},

			"log_type": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Log type. The supported log types for each cloud product (`assumer_name`) are as follows:\n- `APIS`: `APIS-ACCESS`\n- `BH`: `BH-COMMANDLOG`, `BH-FILELOG`\n- `CDB`: `CDB-AUDIT`\n- `CDS`: `CDS-AUDIT`, `CDS-RISK`\n- `CFS`: `CFS-AUDIT`\n- `CLB`: `CMR-SPEND`\n- `CSIP`: `CSIP`\n- `CWP`: `CWP`\n- `DCDB`: `DCDB-AUDIT`, `DCDB-ERROR`, `DCDB-SLOW`\n- `DNSPod`: `DNSPod-RESOLVELOG`\n- `EMR`: `EMR-OPERATION`\n- `HTTPDNS`: `HTTPDNS-RESOLVELOG`\n- `MariaDB`: `MariaDB-AUDIT`, `MariaDB-ERROR`, `MariaDB-SLOW`\n- `MDP`: `MDP-SSAI`\n- `MongoDB`: `MongoDB-AUDIT`, `MongoDB-ErrorLog`, `MongoDB-OperationLog`, `MongoDB-SlowLog`\n- `PostgreSQL`: `PostgreSQL-AUDIT`, `PostgreSQL-ERROR`, `PostgreSQL-SLOW`\n- `TCSS`: `TCSS`\n- `TDSQL-C`: `TDSQL-C-AUDIT`\n- `TDStore`: `TDMYSQL-SLOW`\n- `TencentDB-Redis`: `Redis-AUDIT`, `Redis-ERROR`, `Redis-SLOW`\n- `TEO`: `TEO-INEFERENCE`\n- `llmsgw`: `llmsgw-mcp-security-alarm`.",
			},

			"cloud_product_region": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Cloud product region. The input format varies by log type:\n- Short region code (e.g., `gz`, `sh`, `bj`): applies to APIS (all log types), CDB-AUDIT, TDSQL-C-AUDIT, TDMYSQL-SLOW, DCDB (all log types), MariaDB (all log types), PostgreSQL (all log types), MongoDB-AUDIT (note: different from SlowLog/ErrorLog/OperationLog), TencentDB-Redis (all log types), EMR-OPERATION.\n- Long region code (e.g., `ap-guangzhou`, `ap-shanghai`, `ap-singapore`): applies to CDS (all log types), MongoDB-SlowLog, MongoDB-ErrorLog, MongoDB-OperationLog, DNSPod-RESOLVELOG, HTTPDNS-RESOLVELOG, MDP-SSAI, CFS-AUDIT, TEO-INEFERENCE, TokenHub-ActivityLog, TokenHub-AuditLog, llmsgw-mcp-security-alarm, CSIP, TCSS, TSE, CWP, KHL.\n- BH Polaris name: applies to BH (all log types), values: `overseas-polaris` (Hong Kong and other overseas regions), `fsi-polaris` (finance zone), `general-polaris` (general zone), `intl-sg-prod` (international site).",
			},

			"cls_region": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "CLS target region.",
			},

			"logset_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Log set name, it will be automatically created.",
			},

			"logset_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Log set ID.",
			},

			"topic_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The name of the log topic, it will be automatically created.",
			},

			"topic_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Log theme ID.",
			},

			"extend": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Log configuration extension information, generally used to store additional log delivery configurations.",
			},

			"topic_config": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"encryption": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "Encryption related parameters. This parameter can only be set by whitelisted users in supported regions. Enumerated values:\n- 0: no encryption\n- 1: kms-cls cloud product key encryption. Default is 0.",
						},
						"partition_count": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "Number of topic partitions. 1 is created by default, up to 10 partitions are supported.",
						},
						"auto_split": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Whether to enable automatic splitting. Default is true. Unset means following the API default; explicitly set `false` to disable it.",
						},
						"max_split_partitions": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "The maximum number of partitions allowed per topic after automatic splitting is enabled. Default is 50.",
						},
						"storage_type": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Topic storage type, values: `hot` (standard storage), `cold` (low-frequency storage). Metric topics do not support this configuration. Default is `hot`.",
						},
						"period": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "Log storage time in days. Log topics: 1 to 3600 days for standard storage, 7 to 3600 days for low-frequency storage. Metric topics: 1 to 3600 days. A value of 3640 means permanent retention.",
						},
						"hot_period": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "0: disable log tiering. Non-zero: number of days in standard storage after log tiering is enabled; must be greater than or equal to 7 and less than `period`. Only takes effect when `storage_type` is `hot`; metric topics do not support this configuration.",
						},
						"billing_mode": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "Billing mode. Enumerated values:\n- 0: pay-as-you-go by used features\n- 1: pay by raw log volume (currently only available to a limited number of customers).",
						},
						"describes": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Topic description.",
						},
						"is_source_from": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Whether to record the public network source IP and the server receiving time.",
						},
						"is_web_tracking": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Authentication-free switch. false: disabled; true: enabled. Default is false. After enabling, specified operations are allowed to access the log topic anonymously.",
						},
						"custom_kms_info": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"kms_region": {
										Type:        schema.TypeString,
										Optional:    true,
										Description: "Region supported by KMS, format: `ap-guangzhou`. Refer to the TencentCloud Key Management System documentation.",
									},
									"kms_key_id": {
										Type:        schema.TypeString,
										Optional:    true,
										Description: "KMS key ID.",
									},
								},
							},
							Description: "User-defined KMS key information; if empty, the default key (alias KMS-CLS) is used. Only takes effect when `encryption` is 1.",
						},
						"topic_id": {
							Type:        schema.TypeString,
							Optional:    true,
							ForceNew:    true,
							Description: "User-defined topic ID, format: `custom-part-APPID`. Automatically generated if not set.\n- The custom part supports lowercase letters, digits and `-`, cannot start or end with `-`, and must be 3 to 40 characters long.\n- The suffix must be `-` followed by the user APPID, which can be queried at https://console.cloud.tencent.com/developer.\n- If specified, it must be unique across all regions.",
						},
						"extends": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"anonymous_access": {
										Type:     schema.TypeList,
										Optional: true,
										MaxItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"operations": {
													Type:        schema.TypeList,
													Optional:    true,
													Elem:        &schema.Schema{Type: schema.TypeString},
													Description: "Operation list, supports `trackLog` (JS/HTTP log upload) and `realtimeProducer` (Kafka protocol log upload).",
												},
												"conditions": {
													Type:     schema.TypeList,
													Optional: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"attributes": {
																Type:        schema.TypeString,
																Optional:    true,
																Description: "Condition attribute, currently only supports `VpcID`.",
															},
															"rule": {
																Type:        schema.TypeInt,
																Optional:    true,
																Description: "Condition rule, 1: equal, 2: not equal.",
															},
															"condition_value": {
																Type:        schema.TypeString,
																Optional:    true,
																Description: "The value corresponding to the condition attribute.",
															},
														},
													},
													Description: "Condition list.",
												},
											},
										},
										Description: "Anonymous access configuration of the log topic.",
									},
								},
							},
							Description: "Topic extension information.",
						},
					},
				},
				Description: "Log topic information. When a cloud product log delivery task is created with `topic_name`, a log topic with these attributes will be created. Note: this parameter takes effect only at creation time; the API does not support modifying or querying it, so any change to it will force the task to be recreated.",
			},
		},
	}
}

func resourceTencentCloudClsCloudProductLogTaskCreate(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cls_cloud_product_log_task.create")()
	defer tccommon.InconsistentCheck(d, meta)()

	logId := tccommon.GetLogId(tccommon.ContextNil)

	ctx := tccommon.NewResourceLifeCycleHandleFuncContext(context.Background(), logId, d, meta)

	var (
		instanceId         string
		assumerName        string
		logType            string
		cloudProductRegion string
	)
	var (
		request  = clsv20201016.NewCreateCloudProductLogCollectionRequest()
		response = clsv20201016.NewCreateCloudProductLogCollectionResponse()
	)

	if v, ok := d.GetOk("instance_id"); ok {
		instanceId = v.(string)
	}
	if v, ok := d.GetOk("assumer_name"); ok {
		assumerName = v.(string)
	}
	if v, ok := d.GetOk("log_type"); ok {
		logType = v.(string)
	}
	if v, ok := d.GetOk("cloud_product_region"); ok {
		cloudProductRegion = v.(string)
	}

	request.InstanceId = helper.String(instanceId)

	request.AssumerName = helper.String(assumerName)

	request.LogType = helper.String(logType)

	request.CloudProductRegion = helper.String(cloudProductRegion)

	if v, ok := d.GetOk("cls_region"); ok {
		request.ClsRegion = helper.String(v.(string))
	}

	if v, ok := d.GetOk("logset_name"); ok {
		request.LogsetName = helper.String(v.(string))
	}

	if v, ok := d.GetOk("topic_name"); ok {
		request.TopicName = helper.String(v.(string))
	}

	if v, ok := d.GetOk("extend"); ok {
		request.Extend = helper.String(v.(string))
	}

	if topicConfigList, ok := d.GetOk("topic_config"); ok {
		for _, topicConfigItem := range topicConfigList.([]interface{}) {
			topicConfigMap := topicConfigItem.(map[string]interface{})
			topicConfig := &clsv20201016.CloudProductTopicConfig{}

			if v, ok := topicConfigMap["encryption"]; ok {
				topicConfig.Encryption = helper.Uint64(uint64(v.(int)))
			}

			if v, ok := topicConfigMap["partition_count"]; ok && v.(int) != 0 {
				topicConfig.PartitionCount = helper.Int64(int64(v.(int)))
			}

			// `auto_split` API default is true, so only send it when the user
			// explicitly declared it in the config; the flattened state map
			// cannot distinguish unset from false.
			if isAutoSplitDeclared(d) {
				topicConfig.AutoSplit = helper.Bool(topicConfigMap["auto_split"].(bool))
			}

			if v, ok := topicConfigMap["max_split_partitions"]; ok && v.(int) != 0 {
				topicConfig.MaxSplitPartitions = helper.Int64(int64(v.(int)))
			}
			if v, ok := topicConfigMap["storage_type"]; ok {
				topicConfig.StorageType = helper.String(v.(string))
			}
			if v, ok := topicConfigMap["period"]; ok && v.(int) != 0 {
				topicConfig.Period = helper.Int64(int64(v.(int)))
			}
			if v, ok := topicConfigMap["hot_period"]; ok {
				topicConfig.HotPeriod = helper.Uint64(uint64(v.(int)))
			}
			if v, ok := topicConfigMap["billing_mode"]; ok {
				topicConfig.BillingMode = helper.Uint64(uint64(v.(int)))
			}
			if v, ok := topicConfigMap["describes"]; ok {
				topicConfig.Describes = helper.String(v.(string))
			}
			if v, ok := topicConfigMap["is_source_from"]; ok {
				topicConfig.IsSourceFrom = helper.Bool(v.(bool))
			}
			if v, ok := topicConfigMap["is_web_tracking"]; ok {
				topicConfig.IsWebTracking = helper.Bool(v.(bool))
			}

			if customKmsInfoList, ok := topicConfigMap["custom_kms_info"].([]interface{}); ok && len(customKmsInfoList) > 0 {
				customKmsInfoMap := customKmsInfoList[0].(map[string]interface{})
				customKmsInfo := &clsv20201016.CustomKmsInfo{}
				if v, ok := customKmsInfoMap["kms_region"]; ok {
					customKmsInfo.KmsRegion = helper.String(v.(string))
				}
				if v, ok := customKmsInfoMap["kms_key_id"]; ok {
					customKmsInfo.KmsKeyId = helper.String(v.(string))
				}
				topicConfig.CustomKmsInfo = customKmsInfo
			}

			if v, ok := topicConfigMap["topic_id"]; ok {
				topicConfig.TopicId = helper.String(v.(string))
			}

			if extendsList, ok := topicConfigMap["extends"].([]interface{}); ok && len(extendsList) > 0 {
				extendsMap := extendsList[0].(map[string]interface{})
				extends := &clsv20201016.TopicExtendInfo{}

				if anonymousAccessList, ok := extendsMap["anonymous_access"].([]interface{}); ok && len(anonymousAccessList) > 0 {
					anonymousAccessMap := anonymousAccessList[0].(map[string]interface{})
					anonymousAccess := &clsv20201016.AnonymousInfo{}

					if operations, ok := anonymousAccessMap["operations"].([]interface{}); ok && len(operations) > 0 {
						for _, operation := range operations {
							anonymousAccess.Operations = append(anonymousAccess.Operations, helper.String(operation.(string)))
						}
					}

					if conditions, ok := anonymousAccessMap["conditions"].([]interface{}); ok && len(conditions) > 0 {
						for _, conditionItem := range conditions {
							conditionMap := conditionItem.(map[string]interface{})
							condition := &clsv20201016.ConditionInfo{}
							if v, ok := conditionMap["attributes"]; ok {
								condition.Attributes = helper.String(v.(string))
							}
							if v, ok := conditionMap["rule"]; ok {
								condition.Rule = helper.Uint64(uint64(v.(int)))
							}
							if v, ok := conditionMap["condition_value"]; ok {
								condition.ConditionValue = helper.String(v.(string))
							}
							anonymousAccess.Conditions = append(anonymousAccess.Conditions, condition)
						}
					}

					extends.AnonymousAccess = anonymousAccess
				}

				topicConfig.Extends = extends
			}

			request.TopicConfig = topicConfig
		}
	}

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseClsV20201016Client().CreateCloudProductLogCollectionWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}
		response = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s create cls cloud product log task failed, reason:%+v", logId, err)
		return err
	}

	_ = response

	service := ClsService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}
	conf := tccommon.BuildStateChangeConf([]string{}, []string{"1"}, 10*tccommon.ReadRetryTimeout, time.Second, service.ClsCloudProductLogTaskStateRefreshFunc(ctx, instanceId, assumerName, logType, []string{}))

	if _, e := conf.WaitForState(); e != nil {
		return e
	}

	d.SetId(strings.Join([]string{instanceId, assumerName, logType, cloudProductRegion}, tccommon.FILED_SP))

	return resourceTencentCloudClsCloudProductLogTaskRead(d, meta)
}

func resourceTencentCloudClsCloudProductLogTaskRead(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cls_cloud_product_log_task.read")()
	defer tccommon.InconsistentCheck(d, meta)()

	logId := tccommon.GetLogId(tccommon.ContextNil)

	ctx := tccommon.NewResourceLifeCycleHandleFuncContext(context.Background(), logId, d, meta)

	service := ClsService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}

	idSplit := strings.Split(d.Id(), tccommon.FILED_SP)
	if len(idSplit) != 4 {
		return fmt.Errorf("id is broken,%s", d.Id())
	}
	instanceId := idSplit[0]
	assumerName := idSplit[1]
	logType := idSplit[2]
	cloudProductRegion := idSplit[3]

	_ = d.Set("instance_id", instanceId)

	_ = d.Set("assumer_name", assumerName)

	_ = d.Set("log_type", logType)

	_ = d.Set("cloud_product_region", cloudProductRegion)

	respData, err := service.DescribeClsCloudProductLogTaskById(ctx, instanceId, assumerName, logType)
	if err != nil {
		return err
	}

	if respData == nil {
		d.SetId("")
		log.Printf("[WARN]%s resource `cls_cloud_product_log_task` [%s] not found, please check if it has been deleted.\n", logId, d.Id())
		return nil
	}

	if len(respData.Tasks) > 0 {
		_ = d.Set("topic_id", respData.Tasks[0].TopicId)
		_ = d.Set("logset_id", respData.Tasks[0].LogsetId)
		_ = d.Set("extend", respData.Tasks[0].Extend)
		_ = d.Set("cls_region", respData.Tasks[0].ClsRegion)
	}
	_ = instanceId
	_ = assumerName
	_ = logType
	_ = cloudProductRegion
	return nil
}

func resourceTencentCloudClsCloudProductLogTaskUpdate(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cls_cloud_product_log_task.update")()
	defer tccommon.InconsistentCheck(d, meta)()

	logId := tccommon.GetLogId(tccommon.ContextNil)

	ctx := tccommon.NewResourceLifeCycleHandleFuncContext(context.Background(), logId, d, meta)

	immutableArgs := []string{"instance_id", "assumer_name", "log_type", "cloud_product_region", "cls_region", "logset_name", "topic_name"}
	for _, v := range immutableArgs {
		if d.HasChange(v) {
			return fmt.Errorf("argument `%s` cannot be changed", v)
		}
	}
	idSplit := strings.Split(d.Id(), tccommon.FILED_SP)
	if len(idSplit) != 4 {
		return fmt.Errorf("id is broken,%s", d.Id())
	}
	instanceId := idSplit[0]
	assumerName := idSplit[1]
	logType := idSplit[2]
	cloudProductRegion := idSplit[3]

	needChange := false
	mutableArgs := []string{"extend"}
	for _, v := range mutableArgs {
		if d.HasChange(v) {
			needChange = true
			break
		}
	}

	if needChange {
		request := clsv20201016.NewModifyCloudProductLogCollectionRequest()

		request.InstanceId = helper.String(instanceId)

		request.AssumerName = helper.String(assumerName)

		request.LogType = helper.String(logType)

		request.CloudProductRegion = helper.String(cloudProductRegion)

		if v, ok := d.GetOk("extend"); ok {
			request.Extend = helper.String(v.(string))
		}

		err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
			result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseClsV20201016Client().ModifyCloudProductLogCollectionWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}
			return nil
		})
		if err != nil {
			log.Printf("[CRITAL]%s update cls cloud product log task failed, reason:%+v", logId, err)
			return err
		}
	}

	return resourceTencentCloudClsCloudProductLogTaskRead(d, meta)
}

func resourceTencentCloudClsCloudProductLogTaskDelete(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_cls_cloud_product_log_task.delete")()
	defer tccommon.InconsistentCheck(d, meta)()

	logId := tccommon.GetLogId(tccommon.ContextNil)
	ctx := tccommon.NewResourceLifeCycleHandleFuncContext(context.Background(), logId, d, meta)

	idSplit := strings.Split(d.Id(), tccommon.FILED_SP)
	if len(idSplit) != 4 {
		return fmt.Errorf("id is broken,%s", d.Id())
	}
	instanceId := idSplit[0]
	assumerName := idSplit[1]
	logType := idSplit[2]
	cloudProductRegion := idSplit[3]

	var (
		request  = clsv20201016.NewDeleteCloudProductLogCollectionRequest()
		response = clsv20201016.NewDeleteCloudProductLogCollectionResponse()
	)

	request.InstanceId = helper.String(instanceId)

	request.AssumerName = helper.String(assumerName)

	request.LogType = helper.String(logType)

	request.CloudProductRegion = helper.String(cloudProductRegion)

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseClsV20201016Client().DeleteCloudProductLogCollectionWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}
		response = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s delete cls cloud product log task failed, reason:%+v", logId, err)
		return err
	}

	_ = response

	service := ClsService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}
	conf := tccommon.BuildStateChangeConf([]string{}, []string{"3"}, 10*tccommon.ReadRetryTimeout, time.Second, service.ClsCloudProductLogTaskStateRefreshFunc(ctx, instanceId, assumerName, logType, []string{}))

	if _, e := conf.WaitForState(); e != nil {
		return e
	}
	var (
		request1  = clsv20201016.NewDeleteTopicRequest()
		response1 = clsv20201016.NewDeleteTopicResponse()
	)

	if v, ok := d.GetOk("topic_id"); ok {
		request1.TopicId = helper.String(v.(string))
	}

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseClsV20201016Client().DeleteTopicWithContext(ctx, request1)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request1.GetAction(), request1.ToJsonString(), result.ToJsonString())
		}
		response1 = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s delete cls cloud product log task failed, reason:%+v", logId, err)
		return err
	}

	_ = response1
	var (
		request2  = clsv20201016.NewDeleteLogsetRequest()
		response2 = clsv20201016.NewDeleteLogsetResponse()
	)

	if v, ok := d.GetOk("logset_id"); ok {
		request2.LogsetId = helper.String(v.(string))
	}

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseClsV20201016Client().DeleteLogsetWithContext(ctx, request2)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request2.GetAction(), request2.ToJsonString(), result.ToJsonString())
		}
		response2 = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s delete cls cloud product log task failed, reason:%+v", logId, err)
		return err
	}

	_ = response2
	return nil
}

// isAutoSplitDeclared checks the raw config to tell whether the user
// explicitly set `auto_split` inside `topic_config`. It returns false when
// `auto_split` is omitted (the API default `true` applies) or when the raw
// config is unavailable (e.g. older Terraform CLI), in which case the API
// default is followed as well.
func isAutoSplitDeclared(d *schema.ResourceData) bool {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.Type().IsObjectType() {
		return false
	}
	topicConfigList := rawConfig.GetAttr("topic_config")
	if topicConfigList.IsNull() || !topicConfigList.Type().IsListType() || topicConfigList.LengthInt() == 0 {
		return false
	}
	first := topicConfigList.Index(cty.NumberIntVal(0))
	if first.IsNull() || !first.Type().IsObjectType() {
		return false
	}
	autoSplit := first.GetAttr("auto_split")
	return !autoSplit.IsNull()
}
