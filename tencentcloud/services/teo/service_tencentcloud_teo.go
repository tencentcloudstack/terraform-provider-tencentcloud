package teo

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	teo "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"
	teov20220901 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/teo/v20220901"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

func NewTeoService(client *connectivity.TencentCloudClient) TeoService {
	return TeoService{client: client}
}

type TeoService struct {
	client *connectivity.TencentCloudClient
}

func (me *TeoService) DescribeTeoZone(ctx context.Context, zoneId string) (zone *teo.Zone, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teo.NewDescribeZonesRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "query object", request.ToJsonString(), errRet.Error())
		}
	}()

	if zoneId != "" {
		request.Filters = append(
			request.Filters,
			&teo.AdvancedFilter{
				Name:   helper.String("zone-id"),
				Values: []*string{&zoneId},
			},
		)
	}

	ratelimit.Check(request.GetAction())
	var iacExtInfo connectivity.IacExtInfo
	iacExtInfo.InstanceId = zoneId

	var offset int64 = 0
	var pageSize int64 = 100
	instances := make([]*teo.Zone, 0)

	for {
		request.Offset = &offset
		request.Limit = &pageSize
		ratelimit.Check(request.GetAction())
		response := teo.NewDescribeZonesResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoClient(iacExtInfo).DescribeZones(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), err.Error())
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil || len(response.Response.Zones) < 1 {
			break
		}
		instances = append(instances, response.Response.Zones...)
		if len(response.Response.Zones) < int(pageSize) {
			break
		}
		offset += pageSize
	}

	if len(instances) < 1 {
		return
	}
	zone = instances[0]

	return
}

func (me *TeoService) DeleteTeoZoneById(ctx context.Context, zoneId string) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDeleteZoneRequest()
	request.ZoneId = &zoneId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "delete object", request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseTeoClient().DeleteZone(request)
	if err != nil {
		errRet = err
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	return
}

func (me *TeoService) ConfirmOriginACLUpdate(ctx context.Context, zoneId string) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewConfirmOriginACLUpdateRequest()
	request.ZoneId = &zoneId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().ConfirmOriginACLUpdateWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		return nil
	})

	if err != nil {
		errRet = err
		return err
	}

	return
}

func (me *TeoService) DescribeTeoOriginGroup(ctx context.Context,
	zoneId, originGroupId string) (originGroup *teo.OriginGroup, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teo.NewDescribeOriginGroupRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "query object", request.ToJsonString(), errRet.Error())
		}
	}()

	request.Filters = append(
		request.Filters,
		&teo.AdvancedFilter{
			Name:   helper.String("zone-id"),
			Values: []*string{&zoneId},
		},
	)
	request.Filters = append(
		request.Filters,
		&teo.AdvancedFilter{
			Name:   helper.String("origin-group-id"),
			Values: []*string{&originGroupId},
		},
	)

	var offset uint64 = 0
	var pageSize uint64 = 100
	originGroups := make([]*teo.OriginGroup, 0)

	for {
		request.Offset = &offset
		request.Limit = &pageSize
		ratelimit.Check(request.GetAction())
		response := teo.NewDescribeOriginGroupResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoClient().DescribeOriginGroup(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), err.Error())
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil || len(response.Response.OriginGroups) < 1 {
			break
		}
		originGroups = append(originGroups, response.Response.OriginGroups...)
		if len(response.Response.OriginGroups) < int(pageSize) {
			break
		}
		offset += pageSize
	}

	if len(originGroups) < 1 {
		return
	}
	originGroup = originGroups[0]

	return
}

func (me *TeoService) DeleteTeoOriginGroupById(ctx context.Context, zoneId, originGroupId string) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDeleteOriginGroupRequest()
	request.ZoneId = &zoneId
	request.GroupId = &originGroupId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "delete object", request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseTeoClient().DeleteOriginGroup(request)
	if err != nil {
		errRet = err
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	return
}

func (me *TeoService) DescribeTeoRuleEngine(ctx context.Context, zoneId, ruleId string) (ruleEngine *teo.RuleItem,
	errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeRulesRequest()
		response = teo.NewDescribeRulesResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "query object", request.ToJsonString(), errRet.Error())
		}
	}()

	request.ZoneId = &zoneId
	request.Filters = append(
		request.Filters,
		&teo.Filter{
			Name:   helper.String("rule-id"),
			Values: []*string{&ruleId},
		},
	)
	ratelimit.Check(request.GetAction())
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeRules(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil && response.Response.RuleItems != nil {
		for _, v := range response.Response.RuleItems {
			if *v.RuleId == ruleId {
				ruleEngine = v
				return
			}
		}
	}

	return

}

func (me *TeoService) DescribeTeoRuleEngines(ctx context.Context, zoneId string) (ruleEngines []*teo.RuleItem,
	errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeRulesRequest()
		response = teo.NewDescribeRulesResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "query object", request.ToJsonString(), errRet.Error())
		}
	}()

	request.ZoneId = &zoneId
	ratelimit.Check(request.GetAction())
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeRules(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil && response.Response.RuleItems != nil {
		ruleEngines = response.Response.RuleItems
	}

	return

}

func (me *TeoService) DeleteTeoRuleEngineById(ctx context.Context, zoneId, ruleId string) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDeleteRulesRequest()

	request.ZoneId = &zoneId
	request.RuleIds = []*string{&ruleId}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "delete object", request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseTeoClient().DeleteRules(request)
	if err != nil {
		errRet = err
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	return
}

func (me *TeoService) DescribeTeoApplicationProxy(ctx context.Context,
	zoneId, proxyId string) (applicationProxy *teo.ApplicationProxy, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teo.NewDescribeApplicationProxiesRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "query object", request.ToJsonString(), errRet.Error())
		}
	}()

	if zoneId != "" {
		request.Filters = append(
			request.Filters,
			&teo.Filter{
				Name:   helper.String("zone-id"),
				Values: []*string{&zoneId},
			},
		)
	}

	if proxyId != "" {
		request.Filters = append(
			request.Filters,
			&teo.Filter{
				Name:   helper.String("proxy-id"),
				Values: []*string{&proxyId},
			},
		)
	}

	ratelimit.Check(request.GetAction())

	var offset int64 = 0
	var pageSize int64 = 100
	instances := make([]*teo.ApplicationProxy, 0)

	for {
		request.Offset = &offset
		request.Limit = &pageSize
		ratelimit.Check(request.GetAction())
		response := teo.NewDescribeApplicationProxiesResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoClient().DescribeApplicationProxies(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), err.Error())
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil || len(response.Response.ApplicationProxies) < 1 {
			break
		}
		instances = append(instances, response.Response.ApplicationProxies...)
		if len(response.Response.ApplicationProxies) < int(pageSize) {
			break
		}
		offset += pageSize
	}

	if len(instances) < 1 {
		return
	}
	applicationProxy = instances[0]

	return
}

func (me *TeoService) DeleteTeoApplicationProxyById(ctx context.Context, zoneId, proxyId string) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDeleteApplicationProxyRequest()

	request.ZoneId = &zoneId
	request.ProxyId = &proxyId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "delete object", request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseTeoClient().DeleteApplicationProxy(request)
	if err != nil {
		errRet = err
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	return
}

func (me *TeoService) DescribeTeoApplicationProxyRule(ctx context.Context,
	zoneId, proxyId, ruleId string) (applicationProxyRule *teo.ApplicationProxyRule, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeApplicationProxiesRequest()
		response = teo.NewDescribeApplicationProxiesResponse()
	)

	request.Filters = append(
		request.Filters,
		&teo.Filter{
			Name:   helper.String("zone-id"),
			Values: []*string{&zoneId},
		},
	)
	request.Filters = append(
		request.Filters,
		&teo.Filter{
			Name:   helper.String("proxy-id"),
			Values: []*string{&proxyId},
		},
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "query object", request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeApplicationProxies(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || len(response.Response.ApplicationProxies) < 1 {
		return
	}
	for _, v := range response.Response.ApplicationProxies[0].ApplicationProxyRules {
		if *v.RuleId == ruleId {
			applicationProxyRule = v
			return
		}
	}

	return
}

func (me *TeoService) DeleteTeoApplicationProxyRuleById(ctx context.Context,
	zoneId, proxyId, ruleId string) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDeleteApplicationProxyRuleRequest()

	request.ZoneId = &zoneId
	request.ProxyId = &proxyId
	request.RuleId = &ruleId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "delete object", request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseTeoClient().DeleteApplicationProxyRule(request)
	if err != nil {
		errRet = err
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	return
}

func (me *TeoService) DescribeTeoZoneSetting(ctx context.Context, zoneId string) (zoneSetting *teo.ZoneSetting,
	errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeZoneSettingRequest()
		response = teo.NewDescribeZoneSettingResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "query object", request.ToJsonString(), errRet.Error())
		}
	}()
	request.ZoneId = &zoneId
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeZoneSetting(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil {
		return
	}
	zoneSetting = response.Response.ZoneSetting
	return
}

func (me *TeoService) DescribeTeoDefaultCertificate(ctx context.Context,
	zoneId, certId string) (defaultCertificate *teo.DefaultServerCertInfo, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teo.NewDescribeDefaultCertificatesRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "query object", request.ToJsonString(), errRet.Error())
		}
	}()

	request.Filters = append(
		request.Filters,
		&teo.Filter{
			Name:   helper.String("zone-id"),
			Values: []*string{&zoneId},
		},
	)

	var offset int64 = 0
	var pageSize int64 = 100
	certificates := make([]*teo.DefaultServerCertInfo, 0)

	for {
		request.Offset = &offset
		request.Limit = &pageSize
		ratelimit.Check(request.GetAction())
		response := teo.NewDescribeDefaultCertificatesResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoClient().DescribeDefaultCertificates(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), err.Error())
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil || len(response.Response.DefaultServerCertInfo) < 1 {
			break
		}
		certificates = append(certificates, response.Response.DefaultServerCertInfo...)
		if len(response.Response.DefaultServerCertInfo) < int(pageSize) {
			break
		}
		offset += pageSize
	}

	if len(certificates) < 1 {
		return
	}
	for _, v := range certificates {
		if *v.CertId == certId {
			defaultCertificate = v
			return
		}
	}

	return
}

func (me *TeoService) DescribeTeoZoneAvailablePlansByFilter(ctx context.Context, param map[string]interface{}) (ret []*teo.PlanInfo, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeAvailablePlansRequest()
		response = teo.NewDescribeAvailablePlansResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeAvailablePlans(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || len(response.Response.PlanInfo) < 1 {
		return
	}

	ret = response.Response.PlanInfo
	return
}

func (me *TeoService) DescribeTeoRuleEnginePriority(ctx context.Context,
	zoneId string) (ruleEnginePriority []*teo.RuleItem, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeRulesRequest()
		response = teo.NewDescribeRulesResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, "query object", request.ToJsonString(), errRet.Error())
		}
	}()
	request.ZoneId = &zoneId

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeRules(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil {
		return
	}
	ruleEnginePriority = response.Response.RuleItems
	return
}

func (me *TeoService) DescribeTeoRuleEngineSettingsByFilter(ctx context.Context, param map[string]interface{}) (ret []*teo.RulesSettingAction, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeRulesSettingRequest()
		response = teo.NewDescribeRulesSettingResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeRulesSetting(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || len(response.Response.Actions) < 1 {
		return
	}

	ret = response.Response.Actions
	return
}

func (me *TeoService) CheckZoneComplete(ctx context.Context, zoneId string) error {
	zone, err := me.DescribeTeoZone(ctx, zoneId)
	if err != nil {
		return err
	}
	if zone == nil || zone.Type == nil || zone.Status == nil || zone.CnameStatus == nil {
		return fmt.Errorf("get zone[%s] info failed", zoneId)
	}
	if *zone.Type == "full" && *zone.Status != "active" {
		return fmt.Errorf("`zone.Status` is not `active`, please modify NS records from the domain name provider first")
	}
	if *zone.Type == "partial" && *zone.CnameStatus != "finished" {
		return fmt.Errorf("`zone.CnameStatus` is not `finished`, please verify ownership of the site first")
	}
	return nil
}

func (me *TeoService) DescribeTeoAccelerationDomainById(ctx context.Context, zoneId string, domainName string) (ret *teo.AccelerationDomain, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeAccelerationDomainsRequest()
	request.ZoneId = helper.String(zoneId)
	advancedFilter := &teo.AdvancedFilter{
		Name:   helper.String("domain-name"),
		Values: []*string{helper.String(domainName)},
	}
	request.Filters = append(request.Filters, advancedFilter)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	var (
		offset int64 = 0
		limit  int64 = 200
	)
	var instances []*teo.AccelerationDomain
	for {
		request.Offset = &offset
		request.Limit = &limit
		response := teo.NewDescribeAccelerationDomainsResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoClient().DescribeAccelerationDomains(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || len(response.Response.AccelerationDomains) < 1 {
			break
		}
		instances = append(instances, response.Response.AccelerationDomains...)
		if len(response.Response.AccelerationDomains) < int(limit) {
			break
		}

		offset += limit
	}

	if len(instances) < 1 {
		return
	}

	ret = instances[0]
	return
}

func (me *TeoService) DescribeIdentifications(ctx context.Context, domain string) (identifications []*teo.Identification, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeIdentificationsRequest()
		response = teo.NewDescribeIdentificationsResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, "query object", request.ToJsonString(), errRet.Error())
		}
	}()
	request.Filters = append(
		request.Filters,
		&teo.Filter{
			Name:   helper.String("zone-name"),
			Values: []*string{&domain},
		},
	)

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeIdentifications(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), err.Error())
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil {
		return nil, nil
	}

	identifications = response.Response.Identifications
	return
}

func (me *TeoService) ModifyZoneStatus(ctx context.Context, zoneId string, paused bool, operate string) error {
	logId := tccommon.GetLogId(ctx)

	req := teo.NewModifyZoneStatusRequest()
	req.ZoneId, req.Paused = &zoneId, helper.Bool(paused)
	_, e := me.client.UseTeoClient().ModifyZoneStatus(req)
	if e != nil {
		log.Printf("[CRITAL]%s modify zone status failed, reason:%+v", logId, e)
		return e
	}

	err := resource.Retry(6*tccommon.ReadRetryTimeout, func() *resource.RetryError {
		instance, errRet := me.DescribeTeoZone(ctx, zoneId)
		if errRet != nil {
			return tccommon.RetryError(errRet, tccommon.InternalError)
		}
		if operate == "delete" {
			if *instance.ActiveStatus == "paused" {
				return nil
			}
		} else {
			if *instance.ActiveStatus == "inactive" || *instance.ActiveStatus == "paused" {
				return nil
			}
		}
		return resource.RetryableError(fmt.Errorf("zone status is %v, retry...", *instance.ActiveStatus))
	})
	if err != nil {
		return err
	}

	return nil
}

func (me *TeoService) CheckAccelerationDomainStatus(ctx context.Context, zoneId, domainName, operate string) error {
	d := tccommon.ResourceDataFromContext(ctx)
	var timeout time.Duration

	if d.IsNewResource() {
		timeout = d.Timeout(schema.TimeoutCreate)
	} else {
		timeout = d.Timeout(schema.TimeoutUpdate)
	}
	err := resource.Retry(timeout, func() *resource.RetryError {
		instance, errRet := me.DescribeTeoAccelerationDomainById(ctx, zoneId, domainName)
		if errRet != nil {
			return tccommon.RetryError(errRet, tccommon.InternalError)
		}
		if operate == "delete" {
			if *instance.DomainStatus == "offline" {
				return nil
			}
		} else {
			if *instance.DomainStatus == "online" {
				return nil
			}
		}

		return resource.RetryableError(fmt.Errorf("AccelerationDomain status is %v, retry...", *instance.DomainStatus))
	})
	if err != nil {
		return err
	}

	return nil
}

func (me *TeoService) DescribeTeoApplicationProxyRuleById(ctx context.Context, ruleId string) (ret *teo.ApplicationProxyRule, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeApplicationProxiesRequest()
	response := teo.NewDescribeApplicationProxiesResponse()

	if err := resourceTencentCloudTeoApplicationProxyRuleReadPostFillRequest0(ctx, request); err != nil {
		return nil, err
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeApplicationProxies(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	var tmpRet *teo.ApplicationProxy
	if response.Response == nil || len(response.Response.ApplicationProxies) < 1 {
		return
	}

	tmpRet = response.Response.ApplicationProxies[0]
	if len(tmpRet.ApplicationProxyRules) < 1 {
		return
	}

	for _, info := range tmpRet.ApplicationProxyRules {
		if info.RuleId != nil && *info.RuleId == ruleId {
			ret = info
			break
		}
	}
	return
}

func (me *TeoService) DescribeTeoZoneById(ctx context.Context, zoneId string) (ret *teo.Zone, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeZonesRequest()
	advancedFilter := &teo.AdvancedFilter{
		Name:   helper.String("zone-id"),
		Values: []*string{&zoneId},
	}
	request.Filters = append(request.Filters, advancedFilter)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	var (
		offset int64 = 0
		limit  int64 = 20
	)
	var instances []*teo.Zone
	for {
		request.Offset = &offset
		request.Limit = &limit
		response := teo.NewDescribeZonesResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoClient().DescribeZones(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || len(response.Response.Zones) < 1 {
			break
		}
		instances = append(instances, response.Response.Zones...)
		if len(response.Response.Zones) < int(limit) {
			break
		}

		offset += limit
	}

	if len(instances) < 1 {
		return
	}

	ret = instances[0]
	return
}

func (me *TeoService) DescribeTeoZoneSettingById(ctx context.Context, zoneId string) (ret *teo.ZoneSetting, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeZoneSettingRequest()
	response := teo.NewDescribeZoneSettingResponse()
	request.ZoneId = &zoneId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeZoneSetting(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil {
		return
	}

	ret = response.Response.ZoneSetting
	return
}

func (me *TeoService) DescribeTeoRuleEngineById(ctx context.Context, zoneId string, ruleId string) (ret *teo.RuleItem, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeRulesRequest()
	response := teo.NewDescribeRulesResponse()
	request.ZoneId = helper.String(zoneId)
	filter := &teo.Filter{
		Name:   helper.String("rule-id"),
		Values: []*string{helper.String(ruleId)},
	}
	request.Filters = append(request.Filters, filter)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeRules(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || len(response.Response.RuleItems) < 1 {
		return
	}

	ret = response.Response.RuleItems[0]
	return
}

func (me *TeoService) DescribeTeoOriginGroupById(ctx context.Context, originGroupId string) (ret *teo.OriginGroup, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeOriginGroupRequest()
	advancedFilter := &teo.AdvancedFilter{
		Name:   helper.String("origin-group-id"),
		Values: []*string{helper.String(originGroupId)},
	}
	request.Filters = append(request.Filters, advancedFilter)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	var (
		offset uint64 = 0
		limit  uint64 = 20
	)
	var instances []*teo.OriginGroup
	for {
		request.Offset = &offset
		request.Limit = &limit
		response := teo.NewDescribeOriginGroupResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoClient().DescribeOriginGroup(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || len(response.Response.OriginGroups) < 1 {
			break
		}
		instances = append(instances, response.Response.OriginGroups...)
		if len(response.Response.OriginGroups) < int(limit) {
			break
		}

		offset += limit
	}

	if len(instances) < 1 {
		return
	}

	ret = instances[0]
	return
}

func (me *TeoService) DescribeTeoCertificateConfigById(ctx context.Context, zoneId string, host string) (ret *teo.AccelerationDomain, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeAccelerationDomainsRequest()
	response := teo.NewDescribeAccelerationDomainsResponse()
	request.ZoneId = &zoneId
	advancedFilter := &teo.AdvancedFilter{
		Name:   helper.String("domain-name"),
		Values: []*string{&host},
	}
	request.Filters = append(request.Filters, advancedFilter)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeAccelerationDomains(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || len(response.Response.AccelerationDomains) < 1 {
		return
	}

	ret = response.Response.AccelerationDomains[0]
	return
}

func (me *TeoService) DescribeTeoL4ProxyById(ctx context.Context, zoneId string, proxyId string) (ret *teo.L4Proxy, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeL4ProxyRequest()
	response := teo.NewDescribeL4ProxyResponse()
	request.ZoneId = &zoneId
	filter := &teo.Filter{
		Name:   helper.String("proxy-id"),
		Values: []*string{&proxyId},
	}
	request.Filters = append(request.Filters, filter)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeL4Proxy(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || len(response.Response.L4Proxies) < 1 {
		return
	}

	ret = response.Response.L4Proxies[0]
	return
}

func (me *TeoService) DescribeTeoRealtimeLogDeliveryById(ctx context.Context, zoneId string, taskId string) (ret *teo.RealtimeLogDeliveryTask, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeRealtimeLogDeliveryTasksRequest()
	response := teo.NewDescribeRealtimeLogDeliveryTasksResponse()
	request.ZoneId = helper.String(zoneId)
	advancedFilter := &teo.AdvancedFilter{
		Name:   helper.String("task-id"),
		Values: []*string{helper.String(taskId)},
	}
	request.Filters = append(request.Filters, advancedFilter)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeRealtimeLogDeliveryTasks(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || len(response.Response.RealtimeLogDeliveryTasks) < 1 {
		return
	}

	ret = response.Response.RealtimeLogDeliveryTasks[0]
	return
}

func (me *TeoService) DescribeTeoSecurityIpGroupById(ctx context.Context, zoneId string, groupId string) (ret *teo.DescribeSecurityIPGroupResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeSecurityIPGroupRequest()
	response := teo.NewDescribeSecurityIPGroupResponse()
	request.ZoneId = helper.String(zoneId)
	request.GroupIds = []*int64{helper.StrToInt64Point(groupId)}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoV20220901Client().DescribeSecurityIPGroup(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	ret = response.Response
	return
}

func (me *TeoService) DescribeTeoFunctionById(ctx context.Context, zoneId string, functionId string) (ret *teo.Function, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeFunctionsRequest()
	response := teo.NewDescribeFunctionsResponse()
	request.ZoneId = helper.String(zoneId)
	request.FunctionIds = []*string{helper.String(functionId)}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoV20220901Client().DescribeFunctions(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || len(response.Response.Functions) < 1 {
		return
	}

	ret = response.Response.Functions[0]
	return
}

func (me *TeoService) DescribeTeoFunctionRuleById(ctx context.Context, zoneId string, functionId string, ruleId string) (ret *teo.FunctionRule, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeFunctionRulesRequest()
	response := teo.NewDescribeFunctionRulesResponse()
	request.ZoneId = helper.String(zoneId)
	request.Filters = []*teo.Filter{{
		Name:   helper.String("function-id"),
		Values: []*string{helper.String(functionId)},
	}, {
		Name:   helper.String("rule-id"),
		Values: []*string{helper.String(ruleId)},
	}}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoV20220901Client().DescribeFunctionRules(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || len(response.Response.FunctionRules) < 1 {
		return
	}

	ret = response.Response.FunctionRules[0]
	return
}

func (me *TeoService) DescribeTeoFunctionRulePriorityById(ctx context.Context, zoneId string, functionId string) (ret *teo.DescribeFunctionRulesResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeFunctionRulesRequest()
	response := teo.NewDescribeFunctionRulesResponse()
	request.ZoneId = helper.String(zoneId)
	filter := &teo.Filter{
		Name:   helper.String("function-id"),
		Values: []*string{helper.String(functionId)},
	}
	request.Filters = append(request.Filters, filter)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoV20220901Client().DescribeFunctionRules(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	ret = response.Response
	return
}

func (me *TeoService) DescribeTeoFunctionRuntimeEnvironmentById(ctx context.Context, zoneId string, functionId string) (ret *teo.DescribeFunctionRuntimeEnvironmentResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeFunctionRuntimeEnvironmentRequest()
	response := teo.NewDescribeFunctionRuntimeEnvironmentResponse()
	request.ZoneId = helper.String(zoneId)
	request.FunctionId = helper.String(functionId)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoV20220901Client().DescribeFunctionRuntimeEnvironment(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	ret = response.Response
	return
}

func (me *TeoService) DescribeTeoL7AccSettingById(ctx context.Context, zoneId string) (ret *teo.ZoneConfigParameters, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeL7AccSettingRequest()
	response := teo.NewDescribeL7AccSettingResponse()
	request.ZoneId = helper.String(zoneId)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoV20220901Client().DescribeL7AccSetting(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil {
		return
	}

	ret = response.Response.ZoneSetting
	return
}

func (me *TeoService) DescribeTeoL4ProxyRuleById(ctx context.Context, zoneId string, proxyId string, ruleId string) (ret *teov20220901.L4ProxyRule, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teov20220901.NewDescribeL4ProxyRulesRequest()
	request.ZoneId = helper.String(zoneId)
	request.ProxyId = helper.String(proxyId)
	filter := &teo.Filter{
		Name:   helper.String("rule-id"),
		Values: []*string{helper.String(ruleId)},
	}
	request.Filters = append(request.Filters, filter)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	var (
		offset uint64 = 0
		limit  int64  = 20
	)
	var instances []*teov20220901.L4ProxyRule
	for {
		request.Offset = &offset
		request.Limit = &limit
		response := teo.NewDescribeL4ProxyRulesResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoClient().DescribeL4ProxyRules(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || len(response.Response.L4ProxyRules) < 1 {
			break
		}
		instances = append(instances, response.Response.L4ProxyRules...)
		if len(response.Response.L4ProxyRules) < int(limit) {
			break
		}

		offset = offset + uint64(limit)
	}

	if len(instances) < 1 {
		return
	}

	ret = instances[0]
	return
}

func (me *TeoService) DescribeTeoL7AccRuleById(ctx context.Context, zoneId string, ruleId string) (ret *teov20220901.DescribeL7AccRulesResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teov20220901.NewDescribeL7AccRulesRequest()
	response := teov20220901.NewDescribeL7AccRulesResponse()
	request.ZoneId = helper.String(zoneId)

	if ruleId != "" {
		request.Filters = []*teov20220901.Filter{
			{
				Name:   helper.String("rule-id"),
				Values: helper.Strings([]string{ruleId}),
			},
		}
	}
	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoV20220901Client().DescribeL7AccRules(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil {
		return
	}

	ret = response.Response
	return
}

func (me *TeoService) DescribeTeoSecurityPolicyConfigById(ctx context.Context, zoneId, entity, host, templateId string) (ret *teo.SecurityPolicy, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeSecurityPolicyRequest()
	response := teo.NewDescribeSecurityPolicyResponse()
	request.ZoneId = &zoneId
	request.Entity = &entity
	if host != "" {
		request.Host = &host
	}

	if templateId != "" {
		request.TemplateId = &templateId
	}

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DescribeSecurityPolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	if response.Response == nil {
		return
	}

	ret = response.Response.SecurityPolicy
	return
}

func (me *TeoService) DescribeTeoZonesByFilter(ctx context.Context, param map[string]interface{}) (ret []*teov20220901.Zone, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teov20220901.NewDescribeZonesRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "Filters" {
			request.Filters = v.([]*teov20220901.AdvancedFilter)
		}
		if k == "Order" {
			request.Order = v.(*string)
		}
		if k == "Direction" {
			request.Direction = v.(*string)
		}
	}

	ratelimit.Check(request.GetAction())

	var (
		offset int64 = 0
		limit  int64 = 100
	)
	for {
		request.Offset = &offset
		request.Limit = &limit
		response := teo.NewDescribeZonesResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoClient().DescribeZones(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil || len(response.Response.Zones) < 1 {
			break
		}
		ret = append(ret, response.Response.Zones...)
		if len(response.Response.Zones) < int(limit) {
			break
		}

		offset += limit
	}

	return
}

func (me *TeoService) TeoL7AccRuleStateRefreshFunc(zoneId, taskId string, failStates []string) resource.StateRefreshFunc {
	return func() (interface{}, string, error) {
		request := teov20220901.NewDescribeZoneConfigImportResultRequest()
		request.ZoneId = helper.String(zoneId)
		request.TaskId = helper.String(taskId)
		ratelimit.Check(request.GetAction())
		object, err := me.client.UseTeoV20220901Client().DescribeZoneConfigImportResult(request)

		if err != nil {
			return nil, "", err
		}
		if object == nil || object.Response == nil || object.Response.Status == nil {
			return nil, "", nil
		}
		status := helper.PString(object.Response.Status)
		if len(failStates) > 0 {
			for _, state := range failStates {
				if strings.Contains(status, state) {
					return object, status, fmt.Errorf("teo[%s] sync check task[%s] failed, status is on [%s], return...", zoneId, taskId, status)
				}
			}
		}

		return object, status, nil
	}
}

func (me *TeoService) DescribeTeoDnsRecordById(ctx context.Context, zoneId, recordId string) (ret *teov20220901.DnsRecord, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teov20220901.NewDescribeDnsRecordsRequest()
	request.ZoneId = helper.String(zoneId)
	request.Filters = []*teov20220901.AdvancedFilter{
		{
			Name:   helper.String("id"),
			Values: helper.Strings([]string{recordId}),
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTeoClient().DescribeDnsRecords(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
		if len(response.Response.DnsRecords) > 0 {
			ret = response.Response.DnsRecords[0]
		}
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	return
}

func (me *TeoService) DescribeTeoBindSecurityTemplateById(ctx context.Context, zoneId string, templateId string, entity string) (ret *teov20220901.EntityStatus, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s read teo bind_security_template fail, reason[%s]\n", logId, errRet.Error())
		}
	}()

	// Step 1: use DescribeZones to fetch all zone ids, because
	// DescribeWebSecurityTemplates requires zone ids as input.
	zoneIds, err := me.describeTeoAllZoneIds(ctx)
	if err != nil {
		errRet = err
		return
	}

	if len(zoneIds) < 1 {
		log.Printf("[DEBUG]%s no zone found when reading teo bind_security_template\n", logId)
		return
	}

	// Step 2: DescribeWebSecurityTemplates accepts at most 100 zone ids per
	// request, so we query in batches.
	const batchSize = 100
	for i := 0; i < len(zoneIds); i += batchSize {
		end := i + batchSize
		if end > len(zoneIds) {
			end = len(zoneIds)
		}
		batch := zoneIds[i:end]

		request := teov20220901.NewDescribeWebSecurityTemplatesRequest()
		request.ZoneIds = batch

		ratelimit.Check(request.GetAction())

		var response *teov20220901.DescribeWebSecurityTemplatesResponse
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoV20220901Client().DescribeWebSecurityTemplates(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			errRet = err
			return
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil || response.Response.SecurityPolicyTemplates == nil {
			continue
		}

		// Step 3: filter the matching template id and entity from the response.
		for _, template := range response.Response.SecurityPolicyTemplates {
			if template == nil || template.TemplateId == nil || *template.TemplateId != templateId {
				continue
			}
			if template.BindDomains == nil {
				continue
			}
			for _, bindDomain := range template.BindDomains {
				if bindDomain == nil || bindDomain.Domain == nil || *bindDomain.Domain != entity || *bindDomain.ZoneId != zoneId {
					continue
				}
				status := ""
				if bindDomain.Status != nil {
					status = *bindDomain.Status
				}
				ret = &teov20220901.EntityStatus{
					Entity: helper.String(entity),
					Status: helper.String(status),
				}
				return
			}
		}
	}

	return
}

// describeTeoAllZoneIds fetches all zone ids by paging through DescribeZones.
func (me *TeoService) describeTeoAllZoneIds(ctx context.Context) (zoneIds []*string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teov20220901.NewDescribeZonesRequest()

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var (
		offset int64 = 0
		limit  int64 = 100
	)
	for {
		request.Offset = &offset
		request.Limit = &limit
		ratelimit.Check(request.GetAction())
		response := teov20220901.NewDescribeZonesResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoV20220901Client().DescribeZones(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil || len(response.Response.Zones) < 1 {
			break
		}
		for _, zone := range response.Response.Zones {
			if zone != nil && zone.ZoneId != nil {
				zoneIds = append(zoneIds, zone.ZoneId)
			}
		}
		if len(response.Response.Zones) < int(limit) {
			break
		}
		offset += limit
	}

	return
}

func (me *TeoService) DescribeTeoPlansById(ctx context.Context, planId string) (ret *teo.Plan, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribePlansRequest()
	response := teo.NewDescribePlansResponse()
	request.Filters = []*teo.Filter{
		{
			Name:   helper.String("plan-id"),
			Values: helper.Strings([]string{planId}),
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DescribePlans(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil || result.Response.Plans == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe plans failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	if len(response.Response.Plans) > 0 {
		ret = response.Response.Plans[0]
	}

	return
}

func (me *TeoService) DescribeTeoPlansByFilters(ctx context.Context, paramMap map[string]interface{}) (ret []*teo.Plan, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribePlansRequest()
	response := teo.NewDescribePlansResponse()

	for k, v := range paramMap {
		if k == "Filters" {
			request.Filters = v.([]*teov20220901.Filter)
		}

		if k == "Order" {
			request.Order = v.(*string)
		}

		if k == "Direction" {
			request.Direction = v.(*string)
		}
	}

	var (
		offset int64 = 0
		limit  int64 = 200
	)

	for {
		request.Offset = &offset
		request.Limit = &limit
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTeoClient().DescribePlans(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("Describe plans failed, Response is nil."))
			}

			response = result
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		if len(response.Response.Plans) < 1 {
			break
		}

		ret = append(ret, response.Response.Plans...)
		if len(response.Response.Plans) < int(limit) {
			break
		}

		offset += limit
	}

	return
}

func (me *TeoService) DescribeTeoContentIdentifierById(ctx context.Context, contentId string) (ret *teo.ContentIdentifier, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeContentIdentifiersRequest()
	response := teo.NewDescribeContentIdentifiersResponse()
	request.Filters = []*teo.AdvancedFilter{
		{
			Name:   helper.String("content-id"),
			Values: helper.Strings([]string{contentId}),
			Fuzzy:  helper.Bool(false),
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DescribeContentIdentifiers(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil || len(result.Response.ContentIdentifiers) == 0 {
			return resource.NonRetryableError(fmt.Errorf("Describe teo content identifier failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	if len(response.Response.ContentIdentifiers) != 1 {
		errRet = fmt.Errorf("`ContentIdentifiers` returning multiple values, Should be one.")
		return
	}

	ret = response.Response.ContentIdentifiers[0]
	return
}

func (me *TeoService) DescribeTeoCustomizeErrorPageById(ctx context.Context, zoneId, pageId string) (ret *teo.CustomErrorPage, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeCustomErrorPagesRequest()
	response := teo.NewDescribeCustomErrorPagesResponse()
	request.ZoneId = &zoneId
	request.Filters = []*teo.AdvancedFilter{
		{
			Name:   helper.String("page-id"),
			Values: helper.Strings([]string{pageId}),
			Fuzzy:  helper.Bool(false),
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DescribeCustomErrorPages(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil || len(result.Response.ErrorPages) == 0 {
			return resource.NonRetryableError(fmt.Errorf("Describe teo custom error pages failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	if len(response.Response.ErrorPages) != 1 {
		errRet = fmt.Errorf("`ErrorPages` returning multiple values, Should be one.")
		return
	}

	ret = response.Response.ErrorPages[0]
	return
}

func (me *TeoService) WaitTeoOriginACLById(ctx context.Context, timeout time.Duration, zoneId, status string) (errRet error) {
	logId := tccommon.GetLogId(ctx)
	request := teo.NewDescribeOriginACLRequest()
	request.ZoneId = &zoneId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(timeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeOriginACLWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil || result.Response.OriginACLInfo == nil || result.Response.OriginACLInfo.Status == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe teo origin acl failed, Response is nil."))
		}

		if *result.Response.OriginACLInfo.Status == status {
			return nil
		}

		return resource.RetryableError(fmt.Errorf("TEO zone %s origin acl is still %s. Please contact TEO for assistance.", zoneId, *result.Response.OriginACLInfo.Status))
	})

	return
}

func (me *TeoService) DescribeTeoOriginACLById(ctx context.Context, zoneId string) (originACLInfo *teo.OriginACLInfo, errRet error) {
	logId := tccommon.GetLogId(ctx)
	request := teo.NewDescribeOriginACLRequest()
	response := teo.NewDescribeOriginACLResponse()
	request.ZoneId = &zoneId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeOriginACLWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe teo origin acl failed, Response is nil."))
		}

		response = result
		return nil
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s describe teo origin acl failed, reason:%+v", logId, errRet)
		return
	}

	originACLInfo = response.Response.OriginACLInfo
	return
}

func (me *TeoService) DescribeTeoDdosProtectionConfigById(ctx context.Context, zoneId string) (ret *teo.DDoSProtection, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeDDoSProtectionRequest()
	response := teo.NewDescribeDDoSProtectionResponse()
	request.ZoneId = &zoneId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DescribeDDoSProtection(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe teo ddos protection failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response.DDoSProtection
	return
}

func (me *TeoService) DescribeTeoOriginAclByFilter(ctx context.Context, param map[string]interface{}) (ret *teo.DescribeOriginACLResponseParams, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeOriginACLRequest()
		response = teo.NewDescribeOriginACLResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "ZoneId" {
			request.ZoneId = v.(*string)
		}
	}

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DescribeOriginACL(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe teo origin acl failed, Response is nil."))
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

func (me *TeoService) DescribeTeoWebSecurityTemplateById(ctx context.Context, zoneId, templateId string) (ret *teov20220901.SecurityPolicy, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teov20220901.NewDescribeWebSecurityTemplateRequest()
	request.ZoneId = &zoneId
	request.TemplateId = &templateId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseTeoV20220901Client().DescribeWebSecurityTemplate(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil {
		return
	}

	ret = response.Response.SecurityPolicy
	return
}

func (me *TeoService) DescribeTeoWebSecurityTemplateNameById(ctx context.Context, zoneId string, templateId string) (templateName string, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeWebSecurityTemplatesRequest()
		response = teo.NewDescribeWebSecurityTemplatesResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	request.ZoneIds = []*string{&zoneId}

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoV20220901Client().DescribeWebSecurityTemplates(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || response.Response.SecurityPolicyTemplates == nil {
		return
	}

	for _, template := range response.Response.SecurityPolicyTemplates {
		if template.TemplateId != nil && *template.TemplateId == templateId {
			if template.TemplateName != nil {
				templateName = *template.TemplateName
			}
			break
		}
	}

	return
}

func (me *TeoService) DescribeTeoWebSecurityTemplatesByFilter(ctx context.Context, param map[string]interface{}) (ret []*teov20220901.SecurityPolicyTemplateInfo, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teov20220901.NewDescribeWebSecurityTemplatesRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	if v, ok := param["ZoneIds"]; ok {
		zoneIds := v.([]*string)
		request.ZoneIds = zoneIds
	}

	ratelimit.Check(request.GetAction())

	var response *teov20220901.DescribeWebSecurityTemplatesResponse
	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoV20220901Client().DescribeWebSecurityTemplates(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || response.Response.SecurityPolicyTemplates == nil {
		return
	}

	ret = response.Response.SecurityPolicyTemplates
	return
}

func (me *TeoService) DescribeTeoEnvironmentsByFilter(ctx context.Context, param map[string]interface{}) (ret []*teov20220901.EnvInfo, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teov20220901.NewDescribeEnvironmentsRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "ZoneId" {
			request.ZoneId = v.(*string)
		}
	}

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseTeoV20220901Client().DescribeEnvironments(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if len(response.Response.EnvInfos) < 1 {
		return
	}

	ret = response.Response.EnvInfos
	return
}

func (me *TeoService) DescribeTeoConfigGroupVersionDetailByFilter(ctx context.Context, param map[string]interface{}) (ret *teov20220901.DescribeConfigGroupVersionDetailResponseParams, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teov20220901.NewDescribeConfigGroupVersionDetailRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "ZoneId" {
			request.ZoneId = v.(*string)
		}
		if k == "VersionId" {
			request.VersionId = v.(*string)
		}
	}

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseTeoV20220901Client().DescribeConfigGroupVersionDetail(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil {
		return
	}

	ret = response.Response
	return
}

func (me *TeoService) DescribeTeoConfigGroupVersionsByFilter(ctx context.Context, param map[string]interface{}) (ret []*teov20220901.ConfigGroupVersionInfo, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teov20220901.NewDescribeConfigGroupVersionsRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "ZoneId" {
			request.ZoneId = v.(*string)
		}
		if k == "GroupId" {
			request.GroupId = v.(*string)
		}
		if k == "Filters" {
			request.Filters = v.([]*teov20220901.AdvancedFilter)
		}
	}

	ratelimit.Check(request.GetAction())

	var (
		offset int64 = 0
		limit  int64 = 100
	)
	for {
		request.Offset = &offset
		request.Limit = &limit
		response, err := me.client.UseTeoV20220901Client().DescribeConfigGroupVersions(request)
		if err != nil {
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || len(response.Response.ConfigGroupVersionInfos) < 1 {
			break
		}
		ret = append(ret, response.Response.ConfigGroupVersionInfos...)
		if len(response.Response.ConfigGroupVersionInfos) < int(limit) {
			break
		}

		offset += limit
	}

	return
}

func (me *TeoService) DescribeTeoDeployConfigVersionHistoryByFilter(ctx context.Context, param map[string]interface{}) (ret []*teov20220901.DeployRecord, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teov20220901.NewDescribeDeployHistoryRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "ZoneId" {
			request.ZoneId = v.(*string)
		}
		if k == "EnvId" {
			request.EnvId = v.(*string)
		}
		if k == "Filters" {
			request.Filters = v.([]*teov20220901.AdvancedFilter)
		}
	}

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseTeoV20220901Client().DescribeDeployHistory(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil || len(response.Response.Records) < 1 {
		return
	}

	ret = response.Response.Records
	return
}

func (me *TeoService) DescribeTeoConfigGroupVersionById(ctx context.Context, zoneId, groupId, versionId string) (ret *teov20220901.DescribeConfigGroupVersionDetailResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teov20220901.NewDescribeConfigGroupVersionDetailRequest()
	request.ZoneId = &zoneId
	request.VersionId = &versionId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseTeoV20220901Client().DescribeConfigGroupVersionDetail(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	ret = response.Response
	return
}

func (me *TeoService) DescribeTeoMultiPathGatewaySecretKeyById(ctx context.Context, zoneId string) (ret *string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeMultiPathGatewaySecretKeyRequest()
	request.ZoneId = &zoneId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DescribeMultiPathGatewaySecretKey(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe teo multi path gateway secret key failed, Response is nil."))
		}

		ret = result.Response.SecretKey
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

func (me *TeoService) DescribeTeoIPRegionByFilter(ctx context.Context, param map[string]interface{}) (ret []*teo.IPRegionInfo, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeIPRegionRequest()
		response = teo.NewDescribeIPRegionResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "IPs" {
			request.IPs = v.([]*string)
		}
	}

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeIPRegion(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || len(response.Response.IPRegionInfo) < 1 {
		return
	}

	ret = response.Response.IPRegionInfo
	return
}

func (me *TeoService) DescribeTeoMultiPathGatewayRegionByFilter(ctx context.Context, param map[string]interface{}) (ret []*teo.GatewayRegion, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeMultiPathGatewayRegionsRequest()
		response = teo.NewDescribeMultiPathGatewayRegionsResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "ZoneId" {
			request.ZoneId = v.(*string)
		}
	}

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeMultiPathGatewayRegions(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil || len(response.Response.GatewayRegions) < 1 {
		return
	}

	ret = response.Response.GatewayRegions
	return
}

func (me *TeoService) TeoIdentifyZone(zoneName, domain string) (ascription *teov20220901.AscriptionInfo, fileAscription *teov20220901.FileAscriptionInfo, errRet error) {
	logId := tccommon.GetLogId(tccommon.ContextNil)

	request := teov20220901.NewIdentifyZoneRequest()
	request.ZoneName = &zoneName
	if domain != "" {
		request.Domain = &domain
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseTeoV20220901Client().IdentifyZone(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil {
		return
	}

	ascription = response.Response.Ascription
	fileAscription = response.Response.FileAscription

	return
}

func (me *TeoService) TeoPlanForZone(zoneId, planType string) (resourceNames, dealNames []*string, errRet error) {
	logId := tccommon.GetLogId(tccommon.ContextNil)

	request := teov20220901.NewCreatePlanForZoneRequest()
	request.ZoneId = helper.String(zoneId)
	request.PlanType = helper.String(planType)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseTeoV20220901Client().CreatePlanForZone(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil {
		return
	}

	resourceNames = response.Response.ResourceNames
	dealNames = response.Response.DealNames

	return
}

// DescribeTeoSecurityAPIResourceById paginates DescribeSecurityAPIResource and
// returns the APIResource whose Id matches apiResourceId, or nil if not found.
func (me *TeoService) DescribeTeoSecurityAPIResourceById(ctx context.Context, zoneId, apiResourceId string) (apiResource *teo.APIResource, errRet error) {
	logId := tccommon.GetLogId(ctx)

	var (
		limit  int64 = 100
		offset int64 = 0
	)

	for {
		request := teo.NewDescribeSecurityAPIResourceRequest()
		request.ZoneId = helper.String(zoneId)
		request.Limit = &limit
		request.Offset = &offset

		var (
			pageResources []*teo.APIResource
			pageErr       error
		)

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTeoV20220901Client().DescribeSecurityAPIResource(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			if result == nil || result.Response == nil {
				pageErr = fmt.Errorf("DescribeSecurityAPIResource response is nil")
				return resource.NonRetryableError(pageErr)
			}
			pageResources = result.Response.APIResources
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		for _, r := range pageResources {
			if r.Id != nil && *r.Id == apiResourceId {
				apiResource = r
				return
			}
		}

		if int64(len(pageResources)) < limit {
			// Last page, not found
			return
		}
		offset += limit
	}
}

// DescribeTeoSecurityJSInjectionRuleById paginates DescribeSecurityJSInjectionRule and
// returns the JSInjectionRule whose RuleId matches jsInjectionRuleId, or nil if not found.
func (me *TeoService) DescribeTeoSecurityJSInjectionRuleById(ctx context.Context, zoneId, jsInjectionRuleId string) (jsInjectionRule *teo.JSInjectionRule, errRet error) {
	logId := tccommon.GetLogId(ctx)

	var (
		limit  int64 = 100
		offset int64 = 0
	)

	for {
		request := teo.NewDescribeSecurityJSInjectionRuleRequest()
		request.ZoneId = helper.String(zoneId)
		request.Limit = &limit
		request.Offset = &offset

		var pageRules []*teo.JSInjectionRule

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTeoV20220901Client().DescribeSecurityJSInjectionRule(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("DescribeSecurityJSInjectionRule response is nil"))
			}
			pageRules = result.Response.JSInjectionRules
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		for _, r := range pageRules {
			if r.RuleId != nil && *r.RuleId == jsInjectionRuleId {
				jsInjectionRule = r
				return
			}
		}

		if int64(len(pageRules)) < limit {
			// Last page, not found
			return
		}
		offset += limit
	}
}

func (me *TeoService) ExportZoneConfigByFilter(ctx context.Context, param map[string]interface{}) (ret *teo.ExportZoneConfigResponseParams, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewExportZoneConfigRequest()
		response = teo.NewExportZoneConfigResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "ZoneId" {
			request.ZoneId = v.(*string)
		}
		if k == "Types" {
			request.Types = v.([]*string)
		}
	}

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().ExportZoneConfig(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Export teo zone config failed, Response is nil."))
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

func (me *TeoService) DescribeTeoMultiPathGatewayById(ctx context.Context, zoneId, gatewayId string) (ret *teo.MultiPathGateway, errRet error) {
	logId := tccommon.GetLogId(ctx)

	var (
		limit  int64 = 1000
		offset int64 = 0
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[DescribeMultiPathGateways] fail, reason[%s]\n", logId, errRet.Error())
		}
	}()

	for {
		request := teo.NewDescribeMultiPathGatewaysRequest()
		request.ZoneId = &zoneId
		request.Limit = helper.Int64(limit)
		request.Offset = helper.Int64(offset)

		var gateways []*teo.MultiPathGateway

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTeoV20220901Client().DescribeMultiPathGateways(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("DescribeMultiPathGateways response is nil"))
			}
			gateways = result.Response.Gateways
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		for _, gw := range gateways {
			if gw.GatewayId != nil && *gw.GatewayId == gatewayId {
				ret = gw
				return
			}
		}

		if int64(len(gateways)) < limit {
			break
		}

		offset += limit
	}

	return
}

func (me *TeoService) DescribeTeoConfirmMultiPathGatewayOriginAclById(ctx context.Context, zoneId string, gatewayId string) (ret *teo.MultiPathGatewayOriginACLInfo, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeMultiPathGatewayOriginACLRequest()
	response := teo.NewDescribeMultiPathGatewayOriginACLResponse()
	request.ZoneId = &zoneId
	request.GatewayId = &gatewayId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DescribeMultiPathGatewayOriginACL(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe teo confirm multi path gateway origin acl failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response.MultiPathGatewayOriginACLInfo
	return
}

func (me *TeoService) DescribeTeoMultiPathGatewayLine(ctx context.Context, zoneId, gatewayId, lineId string) (ret *teo.MultiPathGatewayLine, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeMultiPathGatewayLineRequest()
	request.ZoneId = &zoneId
	request.GatewayId = &gatewayId
	request.LineId = &lineId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DescribeMultiPathGatewayLine(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil || result.Response.Line == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe teo multi path gateway line failed, Response is nil."))
		}

		ret = result.Response.Line
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

// DescribeTeoAliasDomainById queries DescribeAliasDomains and returns the AliasDomain
// whose AliasName matches aliasName under the given zoneId, or nil if not found.
func (me *TeoService) DescribeTeoAliasDomainById(ctx context.Context, zoneId, aliasName string) (aliasDomain *teo.AliasDomain, errRet error) {
	logId := tccommon.GetLogId(ctx)

	var (
		limit  int64 = 100
		offset int64 = 0
	)

	for {
		request := teo.NewDescribeAliasDomainsRequest()
		request.ZoneId = helper.String(zoneId)
		request.Limit = helper.Int64(limit)
		request.Offset = helper.Int64(offset)
		request.Filters = []*teo.AdvancedFilter{
			{
				Name:   helper.String("alias-name"),
				Values: []*string{helper.String(aliasName)},
			},
		}

		var pageItems []*teo.AliasDomain

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTeoV20220901Client().DescribeAliasDomains(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("DescribeAliasDomains response is nil"))
			}
			pageItems = result.Response.AliasDomains
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		for _, item := range pageItems {
			if item.AliasName != nil && *item.AliasName == aliasName &&
				item.ZoneId != nil && *item.ZoneId == zoneId {
				aliasDomain = item
				return
			}
		}

		if int64(len(pageItems)) < limit {
			return
		}
		offset += limit
	}
}

// DescribeTeoSecurityAPIServiceById paginates DescribeSecurityAPIService and
// returns the APIService whose Id matches apiServiceId, or nil if not found.
func (me *TeoService) DescribeTeoSecurityAPIServiceById(ctx context.Context, zoneId, apiServiceId string) (apiService *teo.APIService, errRet error) {
	logId := tccommon.GetLogId(ctx)

	var (
		limit  int64 = 100
		offset int64 = 0
	)

	for {
		request := teo.NewDescribeSecurityAPIServiceRequest()
		request.ZoneId = helper.String(zoneId)
		request.Limit = &limit
		request.Offset = &offset

		var pageServices []*teo.APIService

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTeoV20220901Client().DescribeSecurityAPIService(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("DescribeSecurityAPIService response is nil"))
			}
			pageServices = result.Response.APIServices
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		for _, s := range pageServices {
			if s.Id != nil && *s.Id == apiServiceId {
				apiService = s
				return
			}
		}

		if int64(len(pageServices)) < limit {
			// Last page, not found
			return
		}
		offset += limit
	}
}

// DescribeTeoSecurityClientAttesterById paginates DescribeSecurityClientAttester and
// returns the ClientAttester whose Id matches clientAttesterId, or nil if not found.
func (me *TeoService) DescribeTeoSecurityClientAttesterById(ctx context.Context, zoneId, clientAttesterId string) (clientAttester *teo.ClientAttester, errRet error) {
	logId := tccommon.GetLogId(ctx)

	var (
		limit  int64 = 100
		offset int64 = 0
	)

	for {
		request := teo.NewDescribeSecurityClientAttesterRequest()
		request.ZoneId = helper.String(zoneId)
		request.Limit = &limit
		request.Offset = &offset

		var pageAttesters []*teo.ClientAttester

		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTeoV20220901Client().DescribeSecurityClientAttester(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("DescribeSecurityClientAttester response is nil"))
			}
			pageAttesters = result.Response.ClientAttesters
			return nil
		})

		if err != nil {
			errRet = err
			return
		}

		for _, a := range pageAttesters {
			if a.Id != nil && *a.Id == clientAttesterId {
				clientAttester = a
				return
			}
		}

		if int64(len(pageAttesters)) < limit {
			// Last page, not found
			return
		}
		offset += limit
	}
}

func (me *TeoService) DescribeTeoLoadBalancerById(ctx context.Context, zoneId, instanceId string) (loadBalancer *teo.LoadBalancer, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribeLoadBalancerListRequest()
	request.ZoneId = helper.String(zoneId)
	request.Offset = helper.IntUint64(0)
	request.Limit = helper.IntUint64(20)
	request.Filters = []*teo.Filter{
		{
			Name:   helper.String("InstanceId"),
			Values: []*string{helper.String(instanceId)},
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DescribeLoadBalancerList(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeLoadBalancerList response is nil"))
		}

		if len(result.Response.LoadBalancerList) == 0 {
			return nil
		}

		loadBalancer = result.Response.LoadBalancerList[0]
		return nil
	})

	if err != nil {
		errRet = err
	}
	return
}

func (me *TeoService) DescribeTeoPrefetchOriginLimitById(ctx context.Context, zoneId, domainName, area string) (ret *teo.PrefetchOriginLimit, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teo.NewDescribePrefetchOriginLimitRequest()
	request.ZoneId = helper.String(zoneId)
	request.Limit = helper.Int64(int64(100))
	request.Filters = []*teo.Filter{
		{
			Name:   helper.String("domain-name"),
			Values: []*string{helper.String(domainName)},
		},
		{
			Name:   helper.String("area"),
			Values: []*string{helper.String(area)},
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DescribePrefetchOriginLimit(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribePrefetchOriginLimit response is nil"))
		}

		for _, item := range result.Response.Limits {
			if item.DomainName != nil && *item.DomainName == domainName && item.Area != nil && *item.Area == area {
				ret = item
				return nil
			}
		}
		return nil
	})

	if err != nil {
		errRet = err
	}
	return
}

func (me *TeoService) DescribeTeoContentQuotaByFilter(ctx context.Context, param map[string]interface{}) (purgeQuota []*teo.Quota, prefetchQuota []*teo.Quota, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeContentQuotaRequest()
		response = teo.NewDescribeContentQuotaResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	if v, ok := param["zone_id"]; ok {
		request.ZoneId = helper.String(v.(string))
	}

	ratelimit.Check(request.GetAction())

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		result, e := me.client.UseTeoClient().DescribeContentQuota(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response.Response == nil {
		return
	}

	if response.Response.PurgeQuota != nil {
		purgeQuota = response.Response.PurgeQuota
	}
	if response.Response.PrefetchQuota != nil {
		prefetchQuota = response.Response.PrefetchQuota
	}
	return
}

func (me *TeoService) DescribeTeoMultiPathGatewayOriginAclByFilter(ctx context.Context, param map[string]interface{}) (ret *teo.DescribeMultiPathGatewayOriginACLResponseParams, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		request  = teo.NewDescribeMultiPathGatewayOriginACLRequest()
		response = teo.NewDescribeMultiPathGatewayOriginACLResponse()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "ZoneId" {
			request.ZoneId = v.(*string)
		}
		if k == "GatewayId" {
			request.GatewayId = v.(*string)
		}
	}

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoClient().DescribeMultiPathGatewayOriginACL(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe teo multi path gateway origin acl failed, Response is nil."))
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

func (me *TeoService) DescribeTeoMultiPathGatewaysByFilter(ctx context.Context, param map[string]interface{}) (ret []*teov20220901.MultiPathGateway, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teov20220901.NewDescribeMultiPathGatewaysRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "ZoneId" {
			request.ZoneId = v.(*string)
		}
		if k == "Filters" {
			request.Filters = v.([]*teov20220901.Filter)
		}
	}

	ratelimit.Check(request.GetAction())

	var (
		offset int64 = 0
		limit  int64 = 1000
	)
	for {
		request.Offset = &offset
		request.Limit = &limit
		response := teo.NewDescribeMultiPathGatewaysResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoClient().DescribeMultiPathGateways(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil || len(response.Response.Gateways) < 1 {
			break
		}
		ret = append(ret, response.Response.Gateways...)
		if len(response.Response.Gateways) < int(limit) {
			break
		}

		offset += limit
	}

	return
}

func (me *TeoService) DescribeTeoFunctionComponentBindingsById(ctx context.Context, zoneId, functionId string) (ret []*teov20220901.FunctionComponentBinding, errRet error) {
	logId := tccommon.GetLogId(ctx)

	var (
		offset int64 = 0
		limit  int64 = 100
	)
	for {
		request := teov20220901.NewDescribeFunctionComponentBindingsRequest()
		request.ZoneId = helper.String(zoneId)
		request.FunctionId = helper.String(functionId)
		request.Offset = &offset
		request.Limit = &limit

		ratelimit.Check(request.GetAction())
		response := teov20220901.NewDescribeFunctionComponentBindingsResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoV20220901Client().DescribeFunctionComponentBindingsWithContext(ctx, request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), err.Error())
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil {
			break
		}

		if len(response.Response.FunctionComponentBindings) > 0 {
			ret = append(ret, response.Response.FunctionComponentBindings...)
		}

		totalCount := int64(0)
		if response.Response.TotalCount != nil {
			totalCount = *response.Response.TotalCount
		}

		offset += int64(len(response.Response.FunctionComponentBindings))
		if offset >= totalCount || len(response.Response.FunctionComponentBindings) == 0 {
			break
		}
	}

	return
}

func (me *TeoService) DescribeTeoEdgeKvListByFilter(ctx context.Context, param map[string]interface{}) (keys []*string, cursor *string, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teo.NewEdgeKVListRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	if v, ok := param["zone_id"]; ok {
		request.ZoneId = helper.String(v.(string))
	}

	if v, ok := param["namespace"]; ok {
		request.Namespace = helper.String(v.(string))
	}

	if v, ok := param["prefix"]; ok {
		request.Prefix = helper.String(v.(string))
	}

	if v, ok := param["cursor"]; ok {
		request.Cursor = helper.String(v.(string))
	}

	request.Limit = helper.IntInt64(1000)

	for {
		ratelimit.Check(request.GetAction())
		response := teo.NewEdgeKVListResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			result, e := me.client.UseTeoClient().EdgeKVListWithContext(ctx, request)
			if e != nil {
				if strings.Contains(e.Error(), "NotFound") {
					return resource.NonRetryableError(e)
				}
				return tccommon.RetryError(e)
			}
			if result == nil || result.Response == nil {
				log.Printf("[DATASOURCE] read empty, skip SetId, teo_edge_kv_list zone_id=%v namespace=%v", param["zone_id"], param["namespace"])
				return resource.NonRetryableError(fmt.Errorf("teo_edge_kv_list EdgeKVList response is nil"))
			}
			response = result
			return nil
		})
		if err != nil {
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response.Response.Keys != nil {
			keys = append(keys, response.Response.Keys...)
		}

		if response.Response.Cursor != nil {
			cursor = response.Response.Cursor
			if strings.TrimSpace(*response.Response.Cursor) == "" {
				break
			}
			request.Cursor = response.Response.Cursor
		} else {
			break
		}
	}

	return
}

func (me *TeoService) ApplyFreeCertificate(ctx context.Context, zoneId, domain, verificationMethod string) (dnsVerification *teo.DnsVerification, fileVerification *teo.FileVerification, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teov20220901.NewApplyFreeCertificateRequest()
	request.ZoneId = &zoneId
	request.Domain = &domain
	request.VerificationMethod = &verificationMethod

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().ApplyFreeCertificateWithContext(ctx, request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("teo apply_free_certificate response is nil"))
		}

		dnsVerification = result.Response.DnsVerification
		fileVerification = result.Response.FileVerification
		return nil
	})

	if err != nil {
		errRet = err
		return nil, nil, err
	}

	return
}

const (
	// teoFreeCertDnsVerificationFailedCode is the error code returned by CheckFreeCertificateVerification
	// when the verification content of dns_challenge has not been configured or has not taken effect yet.
	teoFreeCertDnsVerificationFailedCode = "FailedOperation.ApplyCertDnsVerificationFailed"
	// teoFreeCertDnsDelegationPendingMessage is the message returned together with
	// teoFreeCertDnsVerificationFailedCode when no DNS delegation record is detected yet.
	teoFreeCertDnsDelegationPendingMessage = "No DNS delegation record detected."
)

// isTeoFreeCertDnsDelegationPending reports whether the error returned by CheckFreeCertificateVerification
// means that the DNS delegation record used by dns_challenge verification has not been detected yet.
// This is a transient state (the record may not be configured or not taken effect yet), so the caller
// should keep polling instead of failing immediately.
func isTeoFreeCertDnsDelegationPending(sdkErr *sdkErrors.TencentCloudSDKError) bool {
	if sdkErr.GetCode() != teoFreeCertDnsVerificationFailedCode {
		return false
	}
	return strings.Contains(strings.ToLower(sdkErr.GetMessage()), strings.ToLower(teoFreeCertDnsDelegationPendingMessage))
}

func (me *TeoService) CheckFreeCertificateVerification(ctx context.Context, zoneId, domain string, timeout time.Duration) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := teov20220901.NewCheckFreeCertificateVerificationRequest()
	request.ZoneId = &zoneId
	request.Domain = &domain

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(timeout, func() *resource.RetryError {
		result, e := me.client.UseTeoV20220901Client().CheckFreeCertificateVerificationWithContext(ctx, request)
		if e != nil {
			if sdkErr, ok := e.(*sdkErrors.TencentCloudSDKError); ok {
				code := sdkErr.GetCode()
				if code == "UnauthorizedOperation.NoPermission" || code == "UnauthorizedOperation.CamUnauthorized" {
					return resource.NonRetryableError(e)
				}
				if isTeoFreeCertDnsDelegationPending(sdkErr) {
					log.Printf("[DEBUG]%s api[%s] dns delegation record not detected yet, keep polling, request body [%s], reason[%s]\n",
						logId, request.GetAction(), request.ToJsonString(), sdkErr.GetMessage())
					return resource.RetryableError(fmt.Errorf("teo apply_free_certificate dns delegation record for domain (%s) is not detected yet, "+
						"please complete the DNS delegation record configuration according to the dns verification content "+
						"and wait for it to take effect: %w", domain, e))
				}
			}
			return resource.RetryableError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil || result.Response.CommonName == nil || *result.Response.CommonName == "" {
			return resource.RetryableError(fmt.Errorf("teo apply_free_certificate verification for domain (%s) is still pending", domain))
		}

		return nil
	})

	return
}

func (me *TeoService) DescribeTeoAvailableOriginACLFamilyByFilter(ctx context.Context, param map[string]interface{}) (ret []*teov20220901.OriginACLFamilyInfo, totalCount *int64, errRet error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = teov20220901.NewDescribeAvailableOriginACLFamilyRequest()
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for k, v := range param {
		if k == "ZoneId" {
			request.ZoneId = v.(*string)
		}
		if k == "Filters" {
			request.Filters = v.([]*teov20220901.Filter)
		}
	}

	var (
		offset uint64 = 0
		limit  uint64 = 100
	)
	for {
		request.Offset = &offset
		request.Limit = &limit
		response := teo.NewDescribeAvailableOriginACLFamilyResponse()
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTeoClient().DescribeAvailableOriginACLFamily(request)
			if e != nil {
				return tccommon.RetryError(e)
			}
			response = result
			return nil
		})
		if err != nil {
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil {
			errRet = fmt.Errorf("[CRITAL]%s api[%s] fail, response is nil", logId, request.GetAction())
			return
		}

		if response.Response.TotalCount != nil {
			totalCount = response.Response.TotalCount
		}

		if len(response.Response.OriginACLFamilyInfos) < 1 {
			break
		}
		ret = append(ret, response.Response.OriginACLFamilyInfos...)
		if len(response.Response.OriginACLFamilyInfos) < int(limit) {
			break
		}

		offset += limit
	}

	return
}

func (me *TeoService) CreateLogStore(ctx context.Context, request *teov20220901.CreateLogStoreRequest) (logStoreId string, err error) {
	logId := tccommon.GetLogId(ctx)
	var response *teov20220901.CreateLogStoreResponse
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().CreateLogStore(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create log store failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create log store failed, reason:%+v", logId, err)
		return
	}

	if response.Response.LogStoreId == nil {
		err = fmt.Errorf("api %s returns empty log store id", request.GetAction())
		return
	}

	logStoreId = *response.Response.LogStoreId

	return
}

func (me *TeoService) DescribeLogStores(ctx context.Context, request *teov20220901.DescribeLogStoresRequest) (logStores []*teov20220901.LogStore, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *teov20220901.DescribeLogStoresResponse
		offset   = int64(0)
		limit    = int64(100)
	)

	logStores = make([]*teov20220901.LogStore, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTeoV20220901Client().DescribeLogStores(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe log stores failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe log stores failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.LogStores) < 1 {
			break
		}

		logStores = append(logStores, response.Response.LogStores...)

		if len(response.Response.LogStores) < int(limit) {
			break
		}

		offset += limit
	}

	return
}

func (me *TeoService) ModifyLogStore(ctx context.Context, request *teov20220901.ModifyLogStoreRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().ModifyLogStore(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify log store failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify log store failed, reason:%+v", logId, err)
	}

	return
}

func (me *TeoService) DeleteLogStore(ctx context.Context, request *teov20220901.DeleteLogStoreRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTeoV20220901Client().DeleteLogStore(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete log store failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete log store failed, reason:%+v", logId, err)
	}

	return
}

func (me *TeoService) DescribeInferenceServiceInstances(ctx context.Context, request *teov20220901.DescribeInferenceServiceInstancesRequest) (instances []*teov20220901.InferenceServiceInstance, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *teov20220901.DescribeInferenceServiceInstancesResponse
		offset   = int64(0)
		limit    = int64(100)
	)

	instances = make([]*teov20220901.InferenceServiceInstance, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTeoV20220901Client().DescribeInferenceServiceInstances(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe inference service instances failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe inference service instances failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.Instances) < 1 {
			break
		}

		instances = append(instances, response.Response.Instances...)

		if len(response.Response.Instances) < int(limit) {
			break
		}

		offset += limit
	}

	return
}
