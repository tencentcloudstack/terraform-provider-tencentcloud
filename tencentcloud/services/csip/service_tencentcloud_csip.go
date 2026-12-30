package csip

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	csip "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/csip/v20221121"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

func NewCsipService(client *connectivity.TencentCloudClient) CsipService {
	return CsipService{client: client}
}

type CsipService struct {
	client *connectivity.TencentCloudClient
}

const csipCheckViewRisksPageSize = uint64(100)
const csipCustomRiskRulesPageSize = uint64(100)

// Terminal states of the async CSIP export job, as reported by the
// ExportStatus field of DescribeExportJobDownloadURL.
const (
	csipCfgRisksExportJobStatusSuccess      = "SUCCESS"
	csipCfgRisksExportJobStatusFailure      = "FAILURE"
	csipCfgRisksExportJobStatusUserCanceled = "USER_CANCELED"
)

// DescribeCheckViewRisks queries the cloud asset configuration risks under the
// check item view. The API pages (Offset/Limit), so this method carries the
// paging loop internally and returns the complete lists; the TotalCount is an
// internal paging detail and never part of the return value.
func (me *CsipService) DescribeCheckViewRisks(ctx context.Context, request *csip.DescribeCheckViewRisksRequest) (
	checkViewRiskList []*csip.CheckViewRiskItem,
	standardNameList []*csip.StandardItem,
	assetTypeList []*csip.AttributeOptionSet,
	providerList []*csip.AttributeOptionSet,
	errRet error,
) {
	logId := tccommon.GetLogId(ctx)
	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var (
		offset uint64 = 0
		limit  uint64 = csipCheckViewRisksPageSize
	)

	checkViewRiskList = make([]*csip.CheckViewRiskItem, 0)
	standardNameList = make([]*csip.StandardItem, 0)
	assetTypeList = make([]*csip.AttributeOptionSet, 0)
	providerList = make([]*csip.AttributeOptionSet, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit

		var response *csip.DescribeCheckViewRisksResponse
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseCsipClient().DescribeCheckViewRisks(request)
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
		if response == nil || response.Response == nil {
			errRet = fmt.Errorf("DescribeCheckViewRisks returned an empty response")
			return
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		checkViewRiskList = append(checkViewRiskList, response.Response.CheckViewRiskList...)
		if len(response.Response.StandardNameList) > 0 {
			standardNameList = append(standardNameList, response.Response.StandardNameList...)
		}
		if len(response.Response.AssetTypeList) > 0 {
			assetTypeList = append(assetTypeList, response.Response.AssetTypeList...)
		}
		if len(response.Response.ProviderList) > 0 {
			providerList = append(providerList, response.Response.ProviderList...)
		}

		if len(response.Response.CheckViewRiskList) < 1 {
			break
		}

		if uint64(len(response.Response.CheckViewRiskList)) < limit {
			break
		}

		offset += limit
	}

	return
}

// DescribeCustomRiskRules queries the custom risk rule configurations.
// The API pages (Offset/Limit) only RiskRuleList; the enumeration and
// statistics lists (provider/asset type/standard names and the four rule
// statistics lists) are returned in full on every page, so they are captured
// from the first page only to avoid page-count duplication. The TotalCount is
// an internal paging detail and never part of the return value.
func (me *CsipService) DescribeCustomRiskRules(ctx context.Context, request *csip.DescribeCustomRiskRulesRequest) (
	riskRuleList []*csip.CustomRiskRuleItem,
	providerList []*csip.AttributeOptionSet,
	assetTypeList []*csip.AttributeOptionSet,
	standardNameList []*csip.StandardItem,
	ruleSeverityList []*csip.RuleStatisticsItem,
	checkTypeList []*csip.RuleStatisticsItem,
	classifyList []*csip.RuleStatisticsItem,
	standardList []*csip.RuleStatisticsItem,
	errRet error,
) {
	logId := tccommon.GetLogId(ctx)
	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var (
		offset uint64 = 0
		limit  uint64 = csipCustomRiskRulesPageSize
	)

	riskRuleList = make([]*csip.CustomRiskRuleItem, 0)
	providerList = make([]*csip.AttributeOptionSet, 0)
	assetTypeList = make([]*csip.AttributeOptionSet, 0)
	standardNameList = make([]*csip.StandardItem, 0)
	ruleSeverityList = make([]*csip.RuleStatisticsItem, 0)
	checkTypeList = make([]*csip.RuleStatisticsItem, 0)
	classifyList = make([]*csip.RuleStatisticsItem, 0)
	standardList = make([]*csip.RuleStatisticsItem, 0)

	// The enumeration and statistics lists are only captured from the first
	// page: the API pages (Offset/Limit) apply to RiskRuleList alone, while
	// the other lists are returned in full on every page.
	firstPage := true
	for {
		request.Offset = &offset
		request.Limit = &limit

		var response *csip.DescribeCustomRiskRulesResponse
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseCsipClient().DescribeCustomRiskRules(request)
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
		if response == nil || response.Response == nil {
			errRet = fmt.Errorf("DescribeCustomRiskRules returned an empty response")
			return
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		riskRuleList = append(riskRuleList, response.Response.RiskRuleList...)
		// Only RiskRuleList is actually paginated: the enumeration and
		// statistics lists are returned in full on every page, so appending
		// them per page duplicates each entry once per page. Capture them
		// from the first page only.
		if firstPage {
			providerList = append(providerList, response.Response.ProviderList...)
			assetTypeList = append(assetTypeList, response.Response.AssetTypeList...)
			standardNameList = append(standardNameList, response.Response.StandardNameList...)
			ruleSeverityList = append(ruleSeverityList, response.Response.RuleSeverityList...)
			checkTypeList = append(checkTypeList, response.Response.CheckTypeList...)
			classifyList = append(classifyList, response.Response.ClassifyList...)
			standardList = append(standardList, response.Response.StandardList...)
			firstPage = false
		}

		if len(response.Response.RiskRuleList) < 1 {
			break
		}

		if uint64(len(response.Response.RiskRuleList)) < limit {
			break
		}

		offset += limit
	}

	return
}

func (me *CsipService) DescribeCsipRiskCenterById(ctx context.Context, taskId string) (riskCenter *csip.ScanTaskInfoList, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := csip.NewDescribeScanTaskListRequest()
	request.Filter = &csip.Filter{
		Filters: []*csip.WhereFilter{
			{
				Name:         common.StringPtr("TaskId"),
				Values:       common.StringPtrs([]string{taskId}),
				OperatorType: common.Int64Ptr(1),
			},
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseCsipClient().DescribeScanTaskList(request)
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || len(response.Response.Data) != 1 {
		return
	}

	riskCenter = response.Response.Data[0]
	return
}

func (me *CsipService) StopCsipRiskCenterById(ctx context.Context, taskId string) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := csip.NewStopRiskCenterTaskRequest()
	request.TaskIdList = []*csip.TaskIdListKey{
		{
			TaskId: common.StringPtr(taskId),
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseCsipClient().StopRiskCenterTask(request)
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	return
}

func (me *CsipService) DeleteCsipRiskCenterById(ctx context.Context, taskId string) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := csip.NewDeleteRiskScanTaskRequest()
	request.TaskIdList = []*csip.TaskIdListKey{
		{
			TaskId: common.StringPtr(taskId),
		},
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())

	response, err := me.client.UseCsipClient().DeleteRiskScanTask(request)
	if err != nil {
		errRet = err
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	return
}

// CreateCFGRisksExportJob creates an export job for the cloud asset
// configuration risks in the check view and returns the export job id. The
// job id is the only input of the async task-query API (see
// WaitCFGRisksExportJobResult); it never reaches a schema.
func (me *CsipService) CreateCFGRisksExportJob(ctx context.Context, request *csip.CreateCFGRisksExportJobRequest) (jobId string, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *csip.CreateCFGRisksExportJobResponse
	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCsipClient().CreateCFGRisksExportJobWithContext(ctx, request)
		if e != nil {
			log.Printf("[CRITAL]%s api[%s] fail, reason:%s", logId, request.GetAction(), e.Error())
			return tccommon.RetryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	if response == nil || response.Response == nil || response.Response.JobId == nil {
		errRet = fmt.Errorf("[CRITAL]%s api[%s] fail, response is nil or JobId is nil", logId, request.GetAction())
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	jobId = *response.Response.JobId
	return
}

// CFGRisksExportJobResult is the terminal result of a cfg risks export job
// polled by WaitCFGRisksExportJobResult. It carries the job id and terminal
// export status plus the pre-signed DownloadURL returned by
// DescribeExportJobDownloadURL on SUCCESS (empty when the API returns no URL).
type CFGRisksExportJobResult struct {
	JobId        string
	ExportStatus string
	DownloadURL  string
}

// WaitCFGRisksExportJobResult polls DescribeExportJobDownloadURL until the
// export job reaches its terminal state. SUCCESS is the success terminal
// state and returns the terminal job result including the pre-signed
// DownloadURL; FAILURE (and USER_CANCELED, reported through the Status filter
// of the same API) are failure terminal states. Any other status keeps
// polling until the given timeout is exceeded. The export job id and the
// member ids of the creation call address the job on the polling API.
func (me *CsipService) WaitCFGRisksExportJobResult(ctx context.Context, jobId string, memberIds []*string, timeout time.Duration) (jobResult *CFGRisksExportJobResult, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := csip.NewDescribeExportJobDownloadURLRequest()
	request.JobID = &jobId
	request.MemberId = memberIds

	err := resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCsipClient().DescribeExportJobDownloadURL(request)
		if e != nil {
			log.Printf("[CRITAL]%s api[%s] fail, reason:%s", logId, request.GetAction(), e.Error())
			return tccommon.RetryError(e)
		}
		if result == nil || result.Response == nil || result.Response.ExportStatus == nil {
			return resource.NonRetryableError(fmt.Errorf("[CRITAL]%s api[%s] response is nil or ExportStatus is nil", logId, request.GetAction()))
		}
		switch *result.Response.ExportStatus {
		case csipCfgRisksExportJobStatusSuccess:
			downloadURL := ""
			if result.Response.DownloadURL != nil {
				downloadURL = *result.Response.DownloadURL
			}
			jobResult = &CFGRisksExportJobResult{
				JobId:        jobId,
				ExportStatus: *result.Response.ExportStatus,
				DownloadURL:  downloadURL,
			}
			return nil
		case csipCfgRisksExportJobStatusFailure, csipCfgRisksExportJobStatusUserCanceled:
			return resource.NonRetryableError(fmt.Errorf("[CRITAL]%s api[%s] export job %s ended with status %s", logId, request.GetAction(), jobId, *result.Response.ExportStatus))
		default:
			return resource.RetryableError(fmt.Errorf("[CRITAL]%s api[%s] export job %s is %s, retrying", logId, request.GetAction(), jobId, *result.Response.ExportStatus))
		}
	})
	if err != nil {
		errRet = err
		return
	}

	return jobResult, nil
}

// CreateCFGRiskPDFReportExportJob creates a cloud asset configuration
// detection risk PDF report export job via the CreateCFGRiskPDFReportExportJob
// API. The API is asynchronous: it returns the export job id, which is the only
// input (besides the member ids) of the DescribeExportJobDownloadURL polling
// below.
func (me *CsipService) CreateCFGRiskPDFReportExportJob(ctx context.Context, request *csip.CreateCFGRiskPDFReportExportJobRequest) (jobId string, errRet error) {
	logId := tccommon.GetLogId(ctx)
	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *csip.CreateCFGRiskPDFReportExportJobResponse
	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCsipClient().CreateCFGRiskPDFReportExportJob(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
				logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create cfg risk pdf report export job failed, Response is nil."))
		}

		response = result
		return nil
	})

	if errRet != nil {
		return
	}

	if response.Response.JobId == nil {
		errRet = fmt.Errorf("api %s returns empty job id", request.GetAction())
		return
	}

	jobId = *response.Response.JobId
	return
}

// CFGRiskPDFReportExportJobResult is the terminal result of a cfg risk PDF
// report export job polled by WaitCFGRiskPDFReportExportJobResult. It carries
// the job id and terminal export status plus the pre-signed DownloadURL
// returned by DescribeExportJobDownloadURL on SUCCESS (empty when the API
// returns no URL).
type CFGRiskPDFReportExportJobResult struct {
	JobId        string
	ExportStatus string
	DownloadURL  string
}

// WaitCFGRiskPDFReportExportJobResult polls DescribeExportJobDownloadURL until
// the cfg risk PDF report export job reaches a terminal status. SUCCESS ends
// the wait successfully and returns the terminal job result including the
// pre-signed DownloadURL; FAILURE and USER_CANCELED are failure terminal states
// (the USER_CANCELED value is part of the documented execution-result enum and
// must not spin the retry loop until the timeout elapses). Any other status
// keeps polling until the given timeout is exceeded. The export job id and the
// member ids of the creation call address the job on the polling API.
func (me *CsipService) WaitCFGRiskPDFReportExportJobResult(ctx context.Context, jobId string, memberIds []*string, timeout time.Duration) (jobResult *CFGRiskPDFReportExportJobResult, errRet error) {
	logId := tccommon.GetLogId(ctx)
	request := csip.NewDescribeExportJobDownloadURLRequest()
	request.JobID = &jobId
	request.MemberId = memberIds

	errRet = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCsipClient().DescribeExportJobDownloadURL(request)
		if e != nil {
			// Error codes get ZERO second-guessing: retry classification is
			// tccommon.RetryError's job (never hand-wrap in RetryableError).
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil || result.Response.ExportStatus == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeExportJobDownloadURL job %s returns empty status", jobId))
		}

		switch *result.Response.ExportStatus {
		case "SUCCESS":
			downloadURL := ""
			if result.Response.DownloadURL != nil {
				downloadURL = *result.Response.DownloadURL
			}
			jobResult = &CFGRiskPDFReportExportJobResult{
				JobId:        jobId,
				ExportStatus: *result.Response.ExportStatus,
				DownloadURL:  downloadURL,
			}
			return nil
		case "FAILURE", "USER_CANCELED":
			return resource.NonRetryableError(fmt.Errorf("cfg risk pdf report export job %s ended with status %s", jobId, *result.Response.ExportStatus))
		default:
			return resource.RetryableError(fmt.Errorf("cfg risk pdf report export job %s status is %s", jobId, *result.Response.ExportStatus))
		}
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s api[%s] fail, job[%s], reason[%s]\n",
			logId, request.GetAction(), jobId, errRet.Error())
		return nil, errRet
	}

	return jobResult, nil
}

const csipOrganizationUserInfoPageSize = int64(100)

// DescribeOrganizationUserInfo queries the list of organization account
// users. The API pages (Filter.Offset/Filter.Limit), so this method carries
// the paging loop internally and returns the complete list; the TotalCount is
// an internal paging detail and never part of the return value. The enum
// lists (JoinTypeLst/CloudTypeLst) are constant across pages, so they are
// collected from the first page only to avoid duplicated entries.
func (me *CsipService) DescribeOrganizationUserInfo(ctx context.Context, request *csip.DescribeOrganizationUserInfoRequest) (
	dataList []*csip.OrganizationUserInfo,
	joinTypeList []*csip.FilterDataObject,
	cloudTypeList []*csip.FilterDataObject,
	errRet error,
) {
	logId := tccommon.GetLogId(ctx)
	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	if request.Filter == nil {
		request.Filter = &csip.Filter{}
	}

	var (
		offset int64 = 0
		limit  int64 = csipOrganizationUserInfoPageSize
	)

	dataList = make([]*csip.OrganizationUserInfo, 0)
	joinTypeList = make([]*csip.FilterDataObject, 0)
	cloudTypeList = make([]*csip.FilterDataObject, 0)

	for {
		request.Filter.Offset = &offset
		request.Filter.Limit = &limit

		var response *csip.DescribeOrganizationUserInfoResponse
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseCsipClient().DescribeOrganizationUserInfo(request)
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
		if response == nil || response.Response == nil {
			errRet = fmt.Errorf("DescribeOrganizationUserInfo returned an empty response")
			return
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		dataList = append(dataList, response.Response.Data...)

		if offset == 0 {
			joinTypeList = append(joinTypeList, response.Response.JoinTypeLst...)
			cloudTypeList = append(cloudTypeList, response.Response.CloudTypeLst...)
		}

		if len(response.Response.Data) < 1 {
			break
		}

		if int64(len(response.Response.Data)) < limit {
			break
		}

		offset += limit
	}

	return
}
