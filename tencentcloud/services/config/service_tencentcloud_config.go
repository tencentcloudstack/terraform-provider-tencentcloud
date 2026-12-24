package config

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	configv20220802 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/config/v20220802"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

func NewConfigService(client *connectivity.TencentCloudClient) ConfigService {
	return ConfigService{client: client}
}

type ConfigService struct {
	client *connectivity.TencentCloudClient
}

func (me *ConfigService) DescribeConfigCompliancePacksByFilter(ctx context.Context, paramMap map[string]interface{}) (items []*configv20220802.ConfigCompliancePack, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListCompliancePacksRequest()
	request.Limit = helper.Uint64(100)
	request.Offset = helper.Uint64(0)

	if v, ok := paramMap["CompliancePackName"]; ok {
		request.CompliancePackName = helper.String(v.(string))
	}

	if v, ok := paramMap["RiskLevel"]; ok {
		request.RiskLevel = v.([]*uint64)
	}

	if v, ok := paramMap["Status"]; ok {
		request.Status = helper.String(v.(string))
	}

	if v, ok := paramMap["ComplianceResult"]; ok {
		request.ComplianceResult = v.([]*string)
	}

	if v, ok := paramMap["OrderType"]; ok {
		request.OrderType = helper.String(v.(string))
	}

	items = make([]*configv20220802.ConfigCompliancePack, 0)

	for {
		var (
			total     uint64
			pageItems []*configv20220802.ConfigCompliancePack
		)

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListCompliancePacksWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list config compliance packs failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			if result.Response.Total != nil {
				total = *result.Response.Total
			}

			pageItems = result.Response.Items
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		items = append(items, pageItems...)

		if uint64(len(items)) >= total {
			break
		}

		*request.Offset += *request.Limit
	}

	return
}

func (me *ConfigService) DescribeConfigListAggregatorsByFilter(ctx context.Context, paramMap map[string]interface{}) (items []*configv20220802.Aggregator, total uint64, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListAggregatorsRequest()
	request.Limit = helper.Uint64(100)
	request.Offset = helper.Uint64(0)

	items = make([]*configv20220802.Aggregator, 0)

	for {
		var (
			pageItems []*configv20220802.Aggregator
		)

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListAggregatorsWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list config aggregators failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			if result.Response.Total != nil {
				total = *result.Response.Total
			}

			pageItems = result.Response.Items
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		items = append(items, pageItems...)

		if uint64(len(items)) >= total {
			break
		}

		*request.Offset += *request.Limit
	}

	return
}

func (me *ConfigService) DescribeConfigListAggregateCompliancePacksByFilter(ctx context.Context, paramMap map[string]interface{}) (items []*configv20220802.ConfigCompliancePack, total uint64, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListAggregateCompliancePacksRequest()
	request.Limit = helper.Uint64(100)
	request.Offset = helper.Uint64(0)

	if v, ok := paramMap["AccountGroupId"]; ok {
		request.AccountGroupId = helper.String(v.(string))
	}

	if v, ok := paramMap["CompliancePackName"]; ok {
		request.CompliancePackName = helper.String(v.(string))
	}

	if v, ok := paramMap["RiskLevel"]; ok {
		request.RiskLevel = v.([]*uint64)
	}

	if v, ok := paramMap["Status"]; ok {
		request.Status = helper.String(v.(string))
	}

	if v, ok := paramMap["ComplianceResult"]; ok {
		request.ComplianceResult = v.([]*string)
	}

	if v, ok := paramMap["OrderType"]; ok {
		request.OrderType = helper.String(v.(string))
	}

	if v, ok := paramMap["IncludeCompliancePackRuleResult"]; ok {
		request.IncludeCompliancePackRuleResult = helper.String(v.(string))
	}

	items = make([]*configv20220802.ConfigCompliancePack, 0)

	for {
		var (
			pageItems []*configv20220802.ConfigCompliancePack
		)

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListAggregateCompliancePacksWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list config aggregate compliance packs failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			if result.Response.Total != nil {
				total = *result.Response.Total
			}

			pageItems = result.Response.Items
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		items = append(items, pageItems...)

		if uint64(len(items)) >= total {
			break
		}

		*request.Offset += *request.Limit
	}

	return
}

func (me *ConfigService) DescribeSystemConfigCompliancePacks(ctx context.Context) (items []*configv20220802.SystemCompliancePack, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListSystemCompliancePacksRequest()
	request.Limit = helper.Int64(100)
	request.Offset = helper.Int64(0)

	items = make([]*configv20220802.SystemCompliancePack, 0)

	for {
		var (
			total     uint64
			pageItems []*configv20220802.SystemCompliancePack
		)

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListSystemCompliancePacksWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list system config compliance packs failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			if result.Response.Total != nil {
				total = *result.Response.Total
			}

			pageItems = result.Response.Items
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		items = append(items, pageItems...)

		if uint64(len(items)) >= total {
			break
		}

		*request.Offset += *request.Limit
	}

	return
}

func (me *ConfigService) DescribeConfigSystemRulesByFilter(ctx context.Context, paramMap map[string]interface{}) (items []*configv20220802.SystemConfigRule, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListSystemRulesRequest()
	request.Limit = helper.Uint64(100)
	request.Offset = helper.Uint64(0)

	if v, ok := paramMap["Keyword"]; ok {
		request.Keyword = helper.String(v.(string))
	}

	if v, ok := paramMap["RiskLevel"]; ok {
		request.RiskLevel = helper.Uint64(uint64(v.(int)))
	}

	items = make([]*configv20220802.SystemConfigRule, 0)

	for {
		var (
			total     uint64
			pageItems []*configv20220802.SystemConfigRule
		)

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListSystemRulesWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list config system rules failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			if result.Response.Total != nil {
				total = *result.Response.Total
			}

			pageItems = result.Response.Items
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		items = append(items, pageItems...)

		if uint64(len(items)) >= total {
			break
		}

		*request.Offset += *request.Limit
	}

	return
}

func (me *ConfigService) DescribeConfigRuleEvaluationResultsByFilter(ctx context.Context, paramMap map[string]interface{}) (items []*configv20220802.EvaluationResult, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListConfigRuleEvaluationResultsRequest()
	request.Limit = helper.Uint64(100)
	request.Offset = helper.Uint64(0)

	if v, ok := paramMap["ConfigRuleId"]; ok {
		request.ConfigRuleId = helper.String(v.(string))
	}

	if v, ok := paramMap["ResourceType"]; ok {
		request.ResourceType = v.([]*string)
	}

	if v, ok := paramMap["ComplianceType"]; ok {
		request.ComplianceType = v.([]*string)
	}

	items = make([]*configv20220802.EvaluationResult, 0)

	for {
		var (
			total     uint64
			pageItems []*configv20220802.EvaluationResult
		)

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListConfigRuleEvaluationResultsWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list config rule evaluation results failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			if result.Response.Total != nil {
				total = *result.Response.Total
			}

			pageItems = result.Response.Items
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		items = append(items, pageItems...)

		if uint64(len(items)) >= total {
			break
		}

		*request.Offset += *request.Limit
	}

	return
}

func (me *ConfigService) DescribeConfigRulesByFilter(ctx context.Context, paramMap map[string]interface{}) (items []*configv20220802.ConfigRule, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListConfigRulesRequest()
	request.Limit = helper.Int64(200)
	request.Offset = helper.Int64(0)

	if v, ok := paramMap["RuleName"]; ok {
		request.RuleName = helper.String(v.(string))
	}

	if v, ok := paramMap["RiskLevel"]; ok {
		request.RiskLevel = v.([]*uint64)
	}

	if v, ok := paramMap["State"]; ok {
		request.State = helper.String(v.(string))
	}

	if v, ok := paramMap["ComplianceResult"]; ok {
		request.ComplianceResult = v.([]*string)
	}

	if v, ok := paramMap["OrderType"]; ok {
		request.OrderType = helper.String(v.(string))
	}

	items = make([]*configv20220802.ConfigRule, 0)

	for {
		var (
			total     uint64
			pageItems []*configv20220802.ConfigRule
		)

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListConfigRulesWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list config rules failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			if result.Response.Total != nil {
				total = *result.Response.Total
			}

			pageItems = result.Response.Items
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		items = append(items, pageItems...)

		if uint64(len(items)) >= total {
			break
		}

		*request.Offset += *request.Limit
	}

	return
}

func (me *ConfigService) DescribeConfigRuleById(ctx context.Context, ruleId string) (ret *configv20220802.ConfigRule, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewDescribeConfigRuleRequest()
	response := configv20220802.NewDescribeConfigRuleResponse()
	request.RuleId = &ruleId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().DescribeConfigRule(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe config rule failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response.ConfigRule
	return
}

func (me *ConfigService) DescribeConfigAlarmPolicyById(ctx context.Context, alarmPolicyId uint64) (ret *configv20220802.AlarmPolicyRsp, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListAlarmPolicyRequest()
	request.Offset = helper.Uint64(0)
	request.Limit = helper.Uint64(200)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for {
		var result *configv20220802.ListAlarmPolicyResponse

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			resp, e := me.client.UseConfigV20220802Client().ListAlarmPolicy(request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if resp == nil || resp.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list config alarm policy failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), resp.ToJsonString())

			result = resp
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		for _, policy := range result.Response.AlarmPolicyList {
			if policy.AlarmPolicyId != nil && *policy.AlarmPolicyId == alarmPolicyId {
				ret = policy
				return
			}
		}

		if len(result.Response.AlarmPolicyList) == 0 {
			break
		}

		*request.Offset++
	}

	return
}

func (me *ConfigService) DescribeConfigRecorder(ctx context.Context) (ret *configv20220802.DescribeConfigRecorderResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewDescribeConfigRecorderRequest()
	response := configv20220802.NewDescribeConfigRecorderResponse()

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().DescribeConfigRecorder(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe config recorder failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response
	return
}

func (me *ConfigService) DescribeConfigDiscoveredResourcesByFilter(ctx context.Context, paramMap map[string]interface{}) (items []*configv20220802.ResourceListInfo, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListDiscoveredResourcesRequest()
	request.MaxResults = helper.Uint64(200)

	if v, ok := paramMap["Filters"]; ok {
		request.Filters = v.([]*configv20220802.Filter)
	}

	if v, ok := paramMap["Tags"]; ok {
		request.Tags = v.([]*configv20220802.Tag)
	}

	if v, ok := paramMap["OrderType"]; ok {
		request.OrderType = helper.String(v.(string))
	}

	items = make([]*configv20220802.ResourceListInfo, 0)

	for {
		var (
			nextToken *string
			pageItems []*configv20220802.ResourceListInfo
		)

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListDiscoveredResourcesWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list config discovered resources failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			nextToken = result.Response.NextToken
			pageItems = result.Response.Items
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		items = append(items, pageItems...)

		if nextToken == nil || *nextToken == "" {
			break
		}

		request.NextToken = nextToken
	}

	return
}

func (me *ConfigService) DescribeConfigResourceTypes(ctx context.Context) (items []*configv20220802.ConfigResource, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListResourceTypesRequest()

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().ListResourceTypesWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("list config resource types failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		items = result.Response.Items
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

func (me *ConfigService) DescribeConfigDeliver(ctx context.Context) (ret *configv20220802.DescribeConfigDeliverResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewDescribeConfigDeliverRequest()
	response := configv20220802.NewDescribeConfigDeliverResponse()

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().DescribeConfigDeliver(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe config deliver failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response
	return
}

func (me *ConfigService) DescribeAggregateConfigDeliver(ctx context.Context, accountGroupId string) (ret *configv20220802.DescribeAggregateConfigDeliverResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewDescribeAggregateConfigDeliverRequest()
	response := configv20220802.NewDescribeAggregateConfigDeliverResponse()

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	request.AccountGroupId = helper.String(accountGroupId)

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().DescribeAggregateConfigDeliver(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe aggregate config deliver failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response
	return
}

func (me *ConfigService) DescribeConfigRemediationById(ctx context.Context, ruleId, remediationId string) (ret *configv20220802.Remediation, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListRemediationsRequest()
	request.Limit = helper.Uint64(200)
	if ruleId != "" {
		request.RuleIds = []*string{&ruleId}
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().ListRemediations(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("list config remediations failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		for _, item := range result.Response.Remediations {
			if item.RemediationId != nil && *item.RemediationId == remediationId {
				ret = item
				return nil
			}
		}

		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

func (me *ConfigService) DescribeConfigCompliancePackById(ctx context.Context, compliancePackId string) (ret *configv20220802.DescribeCompliancePackResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewDescribeCompliancePackRequest()
	response := configv20220802.NewDescribeCompliancePackResponse()
	request.CompliancePackId = &compliancePackId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().DescribeCompliancePack(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe config compliance pack failed, Response is nil"))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response
	return
}

func (me *ConfigService) DescribeAggregateCompliancePackById(ctx context.Context, accountGroupId, compliancePackId string) (ret *configv20220802.DescribeAggregateCompliancePackResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewDescribeAggregateCompliancePackRequest()
	response := configv20220802.NewDescribeAggregateCompliancePackResponse()
	request.AccountGroupId = helper.String(accountGroupId)
	request.CompliancePackId = helper.String(compliancePackId)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().DescribeAggregateCompliancePackWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe aggregate compliance pack failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response
	return
}

func (me *ConfigService) AddAggregateCompliancePack(ctx context.Context, request *configv20220802.AddAggregateCompliancePackRequest) (compliancePackId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().AddAggregateCompliancePackWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("add aggregate compliance pack failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result.Response.CompliancePackId == nil || *result.Response.CompliancePackId == "" {
			return resource.NonRetryableError(fmt.Errorf("add aggregate compliance pack failed, CompliancePackId is empty"))
		}

		compliancePackId = *result.Response.CompliancePackId
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

func (me *ConfigService) UpdateAggregateCompliancePack(ctx context.Context, request *configv20220802.UpdateAggregateCompliancePackRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().UpdateAggregateCompliancePackWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("update aggregate compliance pack failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

func (me *ConfigService) UpdateAggregateCompliancePackStatus(ctx context.Context, request *configv20220802.UpdateAggregateCompliancePackStatusRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().UpdateAggregateCompliancePackStatusWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("update aggregate compliance pack status failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

func (me *ConfigService) DeleteAggregateCompliancePack(ctx context.Context, request *configv20220802.DeleteAggregateCompliancePackRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().DeleteAggregateCompliancePackWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete aggregate compliance pack failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

func (me *ConfigService) DescribeConfigAggregatorById(ctx context.Context, accountGroupId, ownerUin string) (ret *configv20220802.DescribeAggregatorResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewDescribeAggregatorRequest()
	response := configv20220802.NewDescribeAggregatorResponse()
	request.AccountGroupId = &accountGroupId
	request.OwnerUin = helper.StrToUint64Point(ownerUin)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().DescribeAggregatorWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe config aggregator failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response
	return
}

// AddAggregateConfigRule creates an aggregate config rule under an account group.
// The cloud API only returns a RequestId (no RuleId), so the caller must discover
// the new rule's ConfigRuleId via ListAggregateConfigRules afterwards.
func (me *ConfigService) AddAggregateConfigRule(ctx context.Context, request *configv20220802.AddAggregateConfigRuleRequest) (response *configv20220802.AddAggregateConfigRuleResponse, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().AddAggregateConfigRuleWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("add aggregate config rule failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		response = result
		return nil
	})

	return
}

// DescribeAggregateConfigRule fetches a single aggregate config rule by RuleId + AccountGroupId.
// A nil ConfigRule in the response means the rule no longer exists.
func (me *ConfigService) DescribeAggregateConfigRule(ctx context.Context, ruleId, accountGroupId string) (ret *configv20220802.ConfigRule, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewDescribeAggregateConfigRuleRequest()
	request.RuleId = helper.String(ruleId)
	request.AccountGroupId = helper.String(accountGroupId)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().DescribeAggregateConfigRuleWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe aggregate config rule failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		ret = result.Response.ConfigRule
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

// ListAggregateConfigRules lists aggregate config rules filtered by account group and,
// optionally, rule name. It is used to discover the ConfigRuleId of a newly created rule,
// because AddAggregateConfigRule does not return a resource-level identifier.
func (me *ConfigService) ListAggregateConfigRules(ctx context.Context, accountGroupId, ruleName string) (items []*configv20220802.ConfigRule, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewListAggregateConfigRulesRequest()
	request.Limit = helper.Int64(100)
	request.Offset = helper.Int64(0)
	request.AccountGroupId = helper.String(accountGroupId)
	if ruleName != "" {
		request.RuleName = helper.String(ruleName)
	}

	items = make([]*configv20220802.ConfigRule, 0)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for {
		var (
			total     uint64
			pageItems []*configv20220802.ConfigRule
		)

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListAggregateConfigRulesWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list aggregate config rules failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			if result.Response.Total != nil {
				total = *result.Response.Total
			}
			pageItems = result.Response.Items
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		items = append(items, pageItems...)

		if uint64(len(items)) >= total {
			break
		}

		*request.Offset += *request.Limit
	}

	return
}

// DescribeAggregateConfigRules returns the full list of aggregate config rules
// in the account group filtered by the request fields. The request carries
// Limit/Offset, so the pagination loop is built into this method and the API's
// Total stays an internal paging detail (never part of the return value).
func (me *ConfigService) DescribeAggregateConfigRules(ctx context.Context, request *configv20220802.ListAggregateConfigRulesRequest) (items []*configv20220802.ConfigRule, errRet error) {
	logId := tccommon.GetLogId(ctx)

	const pageSize int64 = 100

	items = make([]*configv20220802.ConfigRule, 0)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var offset int64
	for {
		request.Limit = helper.Int64(pageSize)
		request.Offset = helper.Int64(offset)

		var pageItems []*configv20220802.ConfigRule

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListAggregateConfigRulesWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list aggregate config rules failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			pageItems = result.Response.Items
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		if len(pageItems) < 1 {
			break
		}

		items = append(items, pageItems...)

		if int64(len(pageItems)) < pageSize {
			break
		}

		offset += pageSize
	}

	return
}

// UpdateAggregateConfigRule edits an existing aggregate config rule.
func (me *ConfigService) UpdateAggregateConfigRule(ctx context.Context, request *configv20220802.UpdateAggregateConfigRuleRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().UpdateAggregateConfigRuleWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("update aggregate config rule failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		return nil
	})

	return
}

// DeleteAggregateConfigRule deletes a single aggregate config rule by RuleId + AccountGroupId.
func (me *ConfigService) DeleteAggregateConfigRule(ctx context.Context, ruleId, accountGroupId string) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := configv20220802.NewDeleteAggregateConfigRuleRequest()
	request.RuleId = helper.String(ruleId)
	request.AccountGroupId = helper.String(accountGroupId)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseConfigV20220802Client().DeleteAggregateConfigRuleWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete aggregate config rule failed, Response is nil"))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		return nil
	})

	return
}

// DescribeAggregateConfigRuleResourceEvaluationResults returns the full list
// of resource evaluation results of the given account group. The request
// carries Offset/Limit, so the pagination loop is built into this method and
// the API's TotalCount stays an internal paging detail.
func (me *ConfigService) DescribeAggregateConfigRuleResourceEvaluationResults(ctx context.Context, request *configv20220802.ListAggregateConfigRuleResourceEvaluationResultsRequest) (results []*configv20220802.ConfigRuleResourceEvaluationResult, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *configv20220802.ListAggregateConfigRuleResourceEvaluationResultsResponse
		offset   = uint64(0)
		limit    = uint64(100)
	)

	results = make([]*configv20220802.ConfigRuleResourceEvaluationResult, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListAggregateConfigRuleResourceEvaluationResults(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list aggregate config rule resource evaluation results failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s list aggregate config rule resource evaluation results failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.Items) < 1 {
			break
		}

		results = append(results, response.Response.Items...)

		if uint64(len(response.Response.Items)) < limit {
			break
		}

		offset += limit
	}

	return
}

// DescribeAggregateConfigRuleEvaluationResults lists all aggregate config rule
// evaluation results with built-in paging (Offset/Limit), returning the full set.
func (me *ConfigService) DescribeAggregateConfigRuleEvaluationResults(ctx context.Context, request *configv20220802.ListAggregateConfigRuleEvaluationResultsRequest) (items []*configv20220802.AggregateEvaluationResult, errRet error) {
	logId := tccommon.GetLogId(ctx)

	const limit uint64 = 100
	var offset uint64 = 0

	items = make([]*configv20220802.AggregateEvaluationResult, 0)

	for {
		request.Limit = helper.Uint64(limit)
		request.Offset = helper.Uint64(offset)

		var (
			response *configv20220802.ListAggregateConfigRuleEvaluationResultsResponse
		)

		errRet = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseConfigV20220802Client().ListAggregateConfigRuleEvaluationResults(request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("list aggregate config rule evaluation results failed, Response is nil"))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s list aggregate config rule evaluation results failed, reason:%+v", logId, errRet)
			return
		}

		pageItems := response.Response.Items
		if len(pageItems) < 1 {
			break
		}

		items = append(items, pageItems...)

		if len(pageItems) < int(limit) {
			break
		}

		offset += limit
	}

	return
}
