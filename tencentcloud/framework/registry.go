// registry.go is the central, SDKv2-style manifest of every
// terraform-plugin-framework reference shipped by this provider.
//
// Every reference is declared as a `map[name]factory` literal, mirroring
// tencentcloud/provider.go's ResourcesMap / DataSourcesMap:
//
//	"tencentcloud_config_aggregate_compliance_pack": config.NewConfigAggregateCompliancePackResource,
//
// Why a map instead of a slice:
//   - the name Terraform reports for the reference (the type name users write
//     in HCL, or the bare function name) sits next to the constructor, so the
//     file can be searched by name instead of by Go symbol;
//   - duplicate registrations become a compile error, because Go rejects
//     duplicate map keys, instead of the runtime "Duplicate Resource Type
//     Defined" diagnostic raised when the provider schema is first requested;
//   - the key doubles as the expected Metadata TypeName (the Metadata Name for
//     provider-defined functions), which registry_test.go verifies for every
//     entry.
//
// To add a reference: add the services subpackage import (if not already
// present) and exactly one entry in the matching map. No edit to provider.go is
// required.
package framework

import (
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/ags"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/antiddos"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/bdrc"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cam"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cetcd"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/ckafka"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cloudaudit"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cngw"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/config"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cos"
	crs "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/crs"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/csip"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/databuddy"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/dlc"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/fwm"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/ioa"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/kms"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/makers"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/mongodb"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/monitor"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/oceanus"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/ssl"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/ssm"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tco"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tdmysql"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/teo"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tke"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tokenhub"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/waf"
)

// resourcesMap maps every framework managed resource type name to its factory.
var resourcesMap = map[string]func() resource.Resource{
<<<<<<< HEAD
	"tencentcloud_ags_sandbox_instance":                  ags.NewAgsSandboxInstanceResource,
	"tencentcloud_ags_sandbox_tool":                      ags.NewAgsSandboxToolResource,
	"tencentcloud_alb_load_balancer":                     alb.NewAlbLoadBalancerResource,
	"tencentcloud_alb_listener":                          alb.NewAlbListenerResource,
	"tencentcloud_alb_target_group":                      alb.NewAlbTargetGroupResource,
	"tencentcloud_alb_target_group_target":               alb.NewAlbTargetGroupTargetResource,
	"tencentcloud_antiddos_protection":                   antiddos.NewAntiddosProtectionResource,
	"tencentcloud_antiddos_protection_policy":            antiddos.NewAntiddosProtectionPolicyResource,
	"tencentcloud_antiddos_protection_resource":          antiddos.NewAntiddosProtectionResourceResource,
	"tencentcloud_cam_update_password_rule_config":       cam.NewCamUpdatePasswordRuleConfigResource,
	"tencentcloud_cam_user_wo":                           cam.NewCamUserWoResource,
	"tencentcloud_ckafka_system_maintenance_time_config": ckafka.NewCkafkaSystemMaintenanceTimeConfigResource,
	"tencentcloud_cngw_llm_model_service":                cngw.NewCngwLlmModelServiceResource,
	"tencentcloud_config_aggregate_compliance_pack":      config.NewConfigAggregateCompliancePackResource,
	"tencentcloud_config_aggregate_config_rule":          config.NewConfigAggregateConfigRuleResource,
	"tencentcloud_cos_vector_bucket":                     cos.NewCosVectorBucketResource,
	"tencentcloud_cos_vector_bucket_policy":              cos.NewCosVectorBucketPolicyResource,
	"tencentcloud_cos_vector_index":                      cos.NewCosVectorIndexResource,
	"tencentcloud_databuddy_analysis_space":              databuddy.NewDatabuddyAnalysisSpaceResource,
	"tencentcloud_fwm_edge_acl_rule_order_config":        fwm.NewFwmEdgeAclRuleOrderConfigResource,
	"tencentcloud_fwm_nat_acl_rule_order_config":         fwm.NewFwmNatAclRuleOrderConfigResource,
	"tencentcloud_fwm_security_group_rule_order_config":  fwm.NewFwmSecurityGroupRuleOrderConfigResource,
	"tencentcloud_fwm_strategy_order_config":             fwm.NewFwmStrategyOrderConfigResource,
	"tencentcloud_fwm_vpc_acl_rule_order_config":         fwm.NewFwmVpcAclRuleOrderConfigResource,
	"tencentcloud_ioa_delivery_server":                   ioa.NewIoaDeliveryServerResource,
	"tencentcloud_ioa_delivery_strategy":                 ioa.NewIoaDeliveryStrategyResource,
	"tencentcloud_kubernetes_image_cache":                tke.NewKubernetesImageCacheResource,
	"tencentcloud_makers_project":                        makers.NewMakersProjectResource,
	"tencentcloud_makers_project_envs":                   makers.NewMakersProjectEnvsResource,
	"tencentcloud_makers_zone_custom_domain":             makers.NewMakersZoneCustomDomainResource,
	"tencentcloud_monitor_dispense_external_rule":        monitor.NewMonitorDispenseExternalRuleResource,
	"tencentcloud_oceanus_cluster":                       oceanus.NewOceanusClusterResource,
	"tencentcloud_ssm_secret_version_v2":                 ssm.NewSsmSecretVersionV2Resource,
	"tencentcloud_tdmysql_clone_instance":                tdmysql.NewTdmysqlCloneInstanceResource,
	"tencentcloud_tdmysql_dbs_backup":                    tdmysql.NewTdmysqlDbsBackupResource,
	"tencentcloud_tdmysql_dbs_backup_policy_config":      tdmysql.NewTdmysqlDbsBackupPolicyConfigResource,
	"tencentcloud_tdmysql_standby_db_instance":           tdmysql.NewTdmysqlStandbyDbInstanceResource,
	"tencentcloud_tdmysql_user":                          tdmysql.NewTdmysqlUserResource,
	"tencentcloud_tdmysql_user_privilege_config":         tdmysql.NewTdmysqlUserPrivilegeConfigResource,
	"tencentcloud_teo_log_store":                         teo.NewTeoLogStoreResource,
	"tencentcloud_tione_export":                          tione.NewTioneExportResource,
	"tencentcloud_tione_model_service":                   tione.NewTioneModelServiceResource,
	"tencentcloud_tokenhub_api_key":                      tokenhub.NewTokenhubApiKeyResource,
	"tencentcloud_waf_block_page":                        waf.NewWafBlockPageResource,
	"tencentcloud_waf_response_page":                     waf.NewWafResponsePageResource,
=======
	"tencentcloud_ags_sandbox_instance":                           ags.NewAgsSandboxInstanceResource,
	"tencentcloud_ags_sandbox_tool":                               ags.NewAgsSandboxToolResource,
	"tencentcloud_alb_health_check_template":                      alb.NewAlbHealthCheckTemplateResource,
	"tencentcloud_alb_listener":                                   alb.NewAlbListenerResource,
	"tencentcloud_alb_listener_additional_certificate_attachment": alb.NewAlbListenerAdditionalCertificateAttachmentResource,
	"tencentcloud_alb_load_balancer":                              alb.NewAlbLoadBalancerResource,
	"tencentcloud_alb_target_group":                               alb.NewAlbTargetGroupResource,
	"tencentcloud_alb_target_group_target":                        alb.NewAlbTargetGroupTargetResource,
	"tencentcloud_antiddos_protection":                            antiddos.NewAntiddosProtectionResource,
	"tencentcloud_antiddos_protection_policy":                     antiddos.NewAntiddosProtectionPolicyResource,
	"tencentcloud_antiddos_protection_resource":                   antiddos.NewAntiddosProtectionResourceResource,
	"tencentcloud_cam_update_password_rule_config":                cam.NewCamUpdatePasswordRuleConfigResource,
	"tencentcloud_cam_user_wo":                                    cam.NewCamUserWoResource,
	"tencentcloud_ckafka_system_maintenance_time_config":          ckafka.NewCkafkaSystemMaintenanceTimeConfigResource,
	"tencentcloud_config_aggregate_compliance_pack":               config.NewConfigAggregateCompliancePackResource,
	"tencentcloud_config_aggregate_config_rule":                   config.NewConfigAggregateConfigRuleResource,
	"tencentcloud_cos_vector_bucket":                              cos.NewCosVectorBucketResource,
	"tencentcloud_cos_vector_bucket_policy":                       cos.NewCosVectorBucketPolicyResource,
	"tencentcloud_cos_vector_index":                               cos.NewCosVectorIndexResource,
	"tencentcloud_databuddy_analysis_space":                       databuddy.NewDatabuddyAnalysisSpaceResource,
	"tencentcloud_fwm_edge_acl_rule_order_config":                 fwm.NewFwmEdgeAclRuleOrderConfigResource,
	"tencentcloud_fwm_nat_acl_rule_order_config":                  fwm.NewFwmNatAclRuleOrderConfigResource,
	"tencentcloud_fwm_security_group_rule_order_config":           fwm.NewFwmSecurityGroupRuleOrderConfigResource,
	"tencentcloud_fwm_strategy_order_config":                      fwm.NewFwmStrategyOrderConfigResource,
	"tencentcloud_fwm_vpc_acl_rule_order_config":                  fwm.NewFwmVpcAclRuleOrderConfigResource,
	"tencentcloud_ioa_delivery_server":                            ioa.NewIoaDeliveryServerResource,
	"tencentcloud_ioa_delivery_strategy":                          ioa.NewIoaDeliveryStrategyResource,
	"tencentcloud_kubernetes_image_cache":                         tke.NewKubernetesImageCacheResource,
	"tencentcloud_makers_project":                                 makers.NewMakersProjectResource,
	"tencentcloud_makers_project_envs":                            makers.NewMakersProjectEnvsResource,
	"tencentcloud_makers_zone_custom_domain":                      makers.NewMakersZoneCustomDomainResource,
	"tencentcloud_monitor_dispense_external_rule":                 monitor.NewMonitorDispenseExternalRuleResource,
	"tencentcloud_oceanus_cluster":                                oceanus.NewOceanusClusterResource,
	"tencentcloud_ssm_secret_version_v2":                          ssm.NewSsmSecretVersionV2Resource,
	"tencentcloud_tdmysql_clone_instance":                         tdmysql.NewTdmysqlCloneInstanceResource,
	"tencentcloud_tdmysql_dbs_backup":                             tdmysql.NewTdmysqlDbsBackupResource,
	"tencentcloud_tdmysql_dbs_backup_policy_config":               tdmysql.NewTdmysqlDbsBackupPolicyConfigResource,
	"tencentcloud_tdmysql_standby_db_instance":                    tdmysql.NewTdmysqlStandbyDbInstanceResource,
	"tencentcloud_tdmysql_user":                                   tdmysql.NewTdmysqlUserResource,
	"tencentcloud_tdmysql_user_privilege_config":                  tdmysql.NewTdmysqlUserPrivilegeConfigResource,
	"tencentcloud_teo_log_store":                                  teo.NewTeoLogStoreResource,
	"tencentcloud_tione_export":                                   tione.NewTioneExportResource,
	"tencentcloud_tione_model_service":                            tione.NewTioneModelServiceResource,
	"tencentcloud_tokenhub_api_key":                               tokenhub.NewTokenhubApiKeyResource,
	"tencentcloud_waf_block_page":                                 waf.NewWafBlockPageResource,
	"tencentcloud_waf_response_page":                              waf.NewWafResponsePageResource,
>>>>>>> origin/master
}

// dataSourcesMap maps every framework data source type name to its factory.
var dataSourcesMap = map[string]func() datasource.DataSource{
	"tencentcloud_alb_zones":                                                alb.NewAlbZonesDataSource,
	"tencentcloud_alb_system_security_policies":                             alb.NewAlbSystemSecurityPoliciesDataSource,
	"tencentcloud_cetcd_available_versions":                                 cetcd.NewCetcdAvailableVersionsDataSource,
	"tencentcloud_cetcd_quota":                                              cetcd.NewCetcdQuotaDataSource,
	"tencentcloud_cetcd_rpc_method_list":                                    cetcd.NewCetcdRpcMethodListDataSource,
	"tencentcloud_cloudaudit_audit":                                         cloudaudit.NewCloudauditAuditDataSource,
	"tencentcloud_csip_check_view_risks":                                    csip.NewCsipCheckViewRisksDataSource,
	"tencentcloud_config_list_aggregate_compliance_packs":                   config.NewConfigListAggregateCompliancePacksDataSource,
	"tencentcloud_config_aggregate_config_rules":                            config.NewConfigAggregateConfigRulesDataSource,
	"tencentcloud_config_aggregate_config_rule_evaluation_results":          config.NewConfigAggregateConfigRuleEvaluationResultsDataSource,
	"tencentcloud_config_aggregate_config_rule_resource_evaluation_results": config.NewConfigAggregateConfigRuleResourceEvaluationResultsDataSource,
	"tencentcloud_cos_vector_buckets":                                       cos.NewCosVectorBucketsDataSource,
	"tencentcloud_cos_vector_indexes":                                       cos.NewCosVectorIndexesDataSource,
	"tencentcloud_monitor_ext_metric":                                       monitor.NewMonitorExtMetricDataSource,
	"tencentcloud_monitor_ext_namespace":                                    monitor.NewMonitorExtNamespaceDataSource,
	"tencentcloud_monitor_dispense_region":                                  monitor.NewMonitorDispenseRegionDataSource,
	"tencentcloud_makers_deployment_log":                                    makers.NewMakersDeploymentLogDataSource,
	"tencentcloud_makers_deployments":                                       makers.NewMakersDeploymentsDataSource,
	"tencentcloud_tdmysql_sale_info":                                        tdmysql.NewTdmysqlSaleInfoDataSource,
	"tencentcloud_tdmysql_db_engines":                                       tdmysql.NewTdmysqlDbEnginesDataSource,
	"tencentcloud_tdmysql_specs":                                            tdmysql.NewTdmysqlSpecsDataSource,
	"tencentcloud_ags_sandbox_instances":                                    ags.NewAgsSandboxInstancesDataSource,
	"tencentcloud_cetcd_regions":                                            cetcd.NewCetcdRegionsDataSource,
	"tencentcloud_cetcd_instances":                                          cetcd.NewCetcdInstancesDataSource,
	"tencentcloud_tione_images":                                             tione.NewTioneImagesDataSource,
	"tencentcloud_tione_training_tasks":                                     tione.NewTioneTrainingTasksDataSource,
	"tencentcloud_tione_notebooks":                                          tione.NewTioneNotebooksDataSource,
	"tencentcloud_tione_events":                                             tione.NewTioneEventsDataSource,
	"tencentcloud_tione_logs":                                               tione.NewTioneLogsDataSource,
	"tencentcloud_tione_billing_resource_groups":                            tione.NewTioneBillingResourceGroupsDataSource,
	"tencentcloud_tione_billing_resource_group":                             tione.NewTioneBillingResourceGroupDataSource,
	"tencentcloud_tione_billing_resource_group_attached_workspaces":         tione.NewTioneBillingResourceGroupAttachedWorkspacesDataSource,
	"tencentcloud_waf_custom_page_rule":                                     waf.NewWafCustomPageRuleDataSource,
	"tencentcloud_alb_security_policy_capabilities":                         alb.NewAlbSecurityPolicyCapabilitiesDataSource,
}

// functionsMap maps every framework function name to its factory. Function
// names carry no provider prefix (calls already read
// `provider::tencentcloud::<name>`), so the key is the bare name reported by
// Metadata, for example "parse_resource_id".
var functionsMap = map[string]func() function.Function{}

// ephemeralResourcesMap maps every framework ephemeral resource type name to its
// factory.
var ephemeralResourcesMap = map[string]func() ephemeral.EphemeralResource{
	"tencentcloud_cetcd_credential":   cetcd.NewCetcdCredentialEphemeralResource,
	"tencentcloud_ssm_secret_version": ssm.NewSsmSecretVersionEphemeralResource,
}

// listResourcesMap maps every framework list resource type name to its factory.
var listResourcesMap = map[string]func() list.ListResource{}

// actionsMap maps every framework action type name to its factory.
var actionsMap = map[string]func() action.Action{
	"tencentcloud_antiddos_unblock_resources":                antiddos.NewAntiddosUnblockResources,
	"tencentcloud_bdrc_run_copy_pair_tasks":                  bdrc.NewBdrcRunCopyPairTasks,
	"tencentcloud_dlc_initialize_tc_lake":                    dlc.NewDlcInitializeTCLake,
	"tencentcloud_kms_instance":                              kms.NewKmsInstance,
	"tencentcloud_redis_valkey_module":                       crs.NewRedisValkeyModule,
	"tencentcloud_makers_deployment":                         makers.NewMakersDeployment,
	"tencentcloud_mongodb_restore_db_instance":               mongodb.NewMongodbRestoreDbInstance,
	"tencentcloud_organization_provision_role_configuration": tco.NewTcoProvisionRoleConfiguration,
	"tencentcloud_ssl_upload_certificate_instance":           ssl.NewSslUploadCertificateInstance,
	"tencentcloud_ssm_service":                               ssm.NewSsmServiceAction,
	"tencentcloud_fwm_dispatch_strategy":                     fwm.NewFwmDispatchStrategy,
	"tencentcloud_teo_confirm_origin_acl_update":             teo.NewTeoConfirmOriginAclUpdate,
	"tencentcloud_teo_apply_free_certificate":                teo.NewTeoApplyFreeCertificate,
	"tencentcloud_teo_plan_for_zone":                         teo.NewTeoPlanForZoneAction,
}

// factoriesOf converts a name → factory registry map into the factory slice the
// framework provider callbacks expect. The order is whatever Go's map iteration
// yields: the framework stores these factories in maps keyed by type name, so
// registration order has no effect on the provider.
func factoriesOf[T any](factoriesMap map[string]func() T) []func() T {
	factories := make([]func() T, 0, len(factoriesMap))
	for _, factory := range factoriesMap {
		factories = append(factories, factory)
	}
	return factories
}

// frameworkResources returns every framework Resource factory.
func frameworkResources() []func() resource.Resource {
	return factoriesOf(resourcesMap)
}

// frameworkDataSources returns every framework DataSource factory.
func frameworkDataSources() []func() datasource.DataSource {
	return factoriesOf(dataSourcesMap)
}

// frameworkFunctions returns every framework Function factory.
func frameworkFunctions() []func() function.Function {
	return factoriesOf(functionsMap)
}

// frameworkEphemeralResources returns every framework EphemeralResource factory.
func frameworkEphemeralResources() []func() ephemeral.EphemeralResource {
	return factoriesOf(ephemeralResourcesMap)
}

// frameworkListResources returns every framework ListResource factory.
func frameworkListResources() []func() list.ListResource {
	return factoriesOf(listResourcesMap)
}

// frameworkActions returns every framework Action factory.
func frameworkActions() []func() action.Action {
	return factoriesOf(actionsMap)
}
