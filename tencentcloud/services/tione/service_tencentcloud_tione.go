package tione

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

const (
	// TioneModelServiceActionStop is the ModifyModelService ServiceAction that
	// stops a running model service.
	TioneModelServiceActionStop = "STOP"

	// TioneModelServiceStatusStopped is the DescribeModelService Status value
	// reported once a model service has been stopped.
	TioneModelServiceStatusStopped = "Stopped"
)

// NewTioneService returns a TioneService bound to the given client.
func NewTioneService(client *connectivity.TencentCloudClient) TioneService {
	return TioneService{client: client}
}

// TioneService wraps the versioned SDK client of the tione product: every API
// call lives here, with retry and logging.
type TioneService struct {
	client *connectivity.TencentCloudClient
}

// CreateModelService creates a model service and returns its service id. The
// API is asynchronous; the caller waits for the service to become ready via
// WaitTioneModelServiceResult.
func (me *TioneService) CreateModelService(ctx context.Context, request *tionev20211111.CreateModelServiceRequest) (serviceId string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.CreateModelServiceResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().CreateModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create tione model service failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create tione model service failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Service == nil || response.Response.Service.ServiceId == nil || *response.Response.Service.ServiceId == "" {
		err = fmt.Errorf("api %s returns empty service id", request.GetAction())
		return
	}

	serviceId = *response.Response.Service.ServiceId

	return
}

// DescribeModelService queries one model service by its id. A missing service
// yields the shared fwHelper.ErrNotFound sentinel.
func (me *TioneService) DescribeModelService(ctx context.Context, request *tionev20211111.DescribeModelServiceRequest) (service *tionev20211111.Service, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeModelServiceResponse
	)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().DescribeModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe tione model service failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe tione model service failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Service == nil {
		return nil, fwHelper.ErrNotFound
	}

	service = response.Response.Service

	return
}

// ModifyModelService modifies a model service. The API is asynchronous; the
// caller waits for the service to become ready via
// WaitTioneModelServiceResult.
func (me *TioneService) ModifyModelService(ctx context.Context, request *tionev20211111.ModifyModelServiceRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().ModifyModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify tione model service failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify tione model service failed, reason:%+v", logId, err)
	}

	return
}

// ModifyServiceGroupWeights updates the traffic weights of a service group.
// The API is asynchronous; the caller waits via WaitTioneModelServiceResult.
func (me *TioneService) ModifyServiceGroupWeights(ctx context.Context, request *tionev20211111.ModifyServiceGroupWeightsRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().ModifyServiceGroupWeights(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify tione service group weights failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify tione service group weights failed, reason:%+v", logId, err)
	}

	return
}

// DeleteModelService deletes a model service (synchronous API).
func (me *TioneService) DeleteModelService(ctx context.Context, request *tionev20211111.DeleteModelServiceRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().DeleteModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete tione model service failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete tione model service failed, reason:%+v", logId, err)
	}

	return
}

// WaitTioneModelServiceResult polls DescribeModelService until the model
// service reaches a terminal status ("Normal" on success).
func (me *TioneService) WaitTioneModelServiceResult(ctx context.Context, serviceId, tiProjectId, serviceCategory string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tionev20211111.NewDescribeModelServiceRequest()
	)
	request.ServiceId = fwHelper.String(serviceId)
	if tiProjectId != "" {
		request.TiProjectId = fwHelper.String(tiProjectId)
	}
	if serviceCategory != "" {
		request.ServiceCategory = fwHelper.String(serviceCategory)
	}

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTioneV20211111Client().DescribeModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe model service failed, Response is nil."))
		}

		if response.Response.Service == nil {
			return resource.NonRetryableError(fmt.Errorf("model service %s not found while waiting", serviceId))
		}

		status := fwHelper.StringOrEmpty(response.Response.Service.Status)
		businessStatus := fwHelper.StringOrEmpty(response.Response.Service.BusinessStatus)
		switch businessStatus {
		case "CREATE_FAILED", "TIMEOUT_EXCEPTION", "RELEASE_FAILED", "WHITELIST_RELEASE_FAILED":
			return resource.NonRetryableError(fmt.Errorf("model service %s failed with business status %s", serviceId, businessStatus))
		}
		switch status {
		case "Normal":
			return nil
		case "CREATE_FAILED", "TIMEOUT_EXCEPTION", "Abnormal":
			return resource.NonRetryableError(fmt.Errorf("model service %s failed with status %s", serviceId, status))
		default:
			return resource.RetryableError(fmt.Errorf("model service %s status is %s, waiting for Normal", serviceId, status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, model service[%s], reason[%s]\n", logId, request.GetAction(), serviceId, err.Error())
	}

	return
}

// WaitTioneModelServiceWeight polls DescribeModelService until the service
// weight reported by the cloud equals expectedWeight. ModifyServiceGroupWeights
// is asynchronous and does not return a task id, so the weight value itself is
// the completion signal.
func (me *TioneService) WaitTioneModelServiceWeight(ctx context.Context, serviceId, tiProjectId, serviceCategory string, expectedWeight int64, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tionev20211111.NewDescribeModelServiceRequest()
	)
	request.ServiceId = fwHelper.String(serviceId)
	if tiProjectId != "" {
		request.TiProjectId = fwHelper.String(tiProjectId)
	}
	if serviceCategory != "" {
		request.ServiceCategory = fwHelper.String(serviceCategory)
	}

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTioneV20211111Client().DescribeModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe model service failed, Response is nil."))
		}

		if response.Response.Service == nil {
			return resource.NonRetryableError(fmt.Errorf("model service %s not found while waiting for weight", serviceId))
		}

		service := response.Response.Service
		switch fwHelper.StringOrEmpty(service.BusinessStatus) {
		case "CREATE_FAILED", "TIMEOUT_EXCEPTION", "RELEASE_FAILED", "WHITELIST_RELEASE_FAILED":
			return resource.NonRetryableError(fmt.Errorf("model service %s failed with business status %s while updating weight", serviceId, fwHelper.StringOrEmpty(service.BusinessStatus)))
		}
		switch fwHelper.StringOrEmpty(service.Status) {
		case "CREATE_FAILED", "TIMEOUT_EXCEPTION", "Abnormal":
			return resource.NonRetryableError(fmt.Errorf("model service %s failed with status %s while updating weight", serviceId, fwHelper.StringOrEmpty(service.Status)))
		}

		if service.Weight != nil && *service.Weight == expectedWeight {
			return nil
		}

		currentWeight := "null"
		if service.Weight != nil {
			currentWeight = fmt.Sprintf("%d", *service.Weight)
		}

		return resource.RetryableError(fmt.Errorf("model service %s weight is %s, waiting for %d", serviceId, currentWeight, expectedWeight))
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, model service[%s], reason[%s]\n", logId, request.GetAction(), serviceId, err.Error())
	}

	return
}

// StopTioneModelService stops a running model service so that it can be
// deleted: a running service cannot be deleted, so ModifyModelService is
// called with ServiceAction "STOP" and the caller waits until
// DescribeModelService reports the Stopped status. A service that is already
// stopped (or already gone) is left untouched.
func (me *TioneService) StopTioneModelService(ctx context.Context, serviceId, tiProjectId, serviceCategory string, timeout time.Duration) (err error) {
	logId := tccommon.GetLogId(ctx)

	describeRequest := tionev20211111.NewDescribeModelServiceRequest()
	describeRequest.ServiceId = fwHelper.String(serviceId)
	if tiProjectId != "" {
		describeRequest.TiProjectId = fwHelper.String(tiProjectId)
	}
	if serviceCategory != "" {
		describeRequest.ServiceCategory = fwHelper.String(serviceCategory)
	}

	service, err := me.DescribeModelService(ctx, describeRequest)
	if err != nil {
		if errors.Is(err, fwHelper.ErrNotFound) {
			// Already gone: nothing left to stop.
			return nil
		}
		return
	}
	if service == nil || fwHelper.StringOrEmpty(service.Status) == TioneModelServiceStatusStopped {
		return nil
	}

	modifyModelServiceRequest := tionev20211111.NewModifyModelServiceRequest()
	modifyModelServiceRequest.ServiceId = fwHelper.String(serviceId)
	if tiProjectId != "" {
		modifyModelServiceRequest.TiProjectId = fwHelper.String(tiProjectId)
	}
	modifyModelServiceRequest.ServiceAction = fwHelper.String(TioneModelServiceActionStop)
	if err = me.ModifyModelService(ctx, modifyModelServiceRequest); err != nil {
		return
	}

	err = me.waitTioneModelServiceStopped(ctx, serviceId, tiProjectId, serviceCategory, timeout)
	if err != nil {
		log.Printf("[CRITAL]%s stop model service[%s] failed, reason[%s]\n", logId, serviceId, err.Error())
	}

	return
}

// waitTioneModelServiceStopped polls DescribeModelService until the model
// service reaches the Stopped status, which is the terminal status of a
// ServiceAction "STOP" update.
func (me *TioneService) waitTioneModelServiceStopped(ctx context.Context, serviceId, tiProjectId, serviceCategory string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tionev20211111.NewDescribeModelServiceRequest()
	)
	request.ServiceId = fwHelper.String(serviceId)
	if tiProjectId != "" {
		request.TiProjectId = fwHelper.String(tiProjectId)
	}
	if serviceCategory != "" {
		request.ServiceCategory = fwHelper.String(serviceCategory)
	}

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTioneV20211111Client().DescribeModelService(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe model service failed, Response is nil."))
		}

		if response.Response.Service == nil {
			// Deleted while waiting: there is nothing left to stop.
			return nil
		}

		status := fwHelper.StringOrEmpty(response.Response.Service.Status)
		switch status {
		case TioneModelServiceStatusStopped:
			return nil
		case "CREATE_FAILED", "TIMEOUT_EXCEPTION", "Abnormal":
			return resource.NonRetryableError(fmt.Errorf("model service %s failed with status %s while stopping", serviceId, status))
		default:
			return resource.RetryableError(fmt.Errorf("model service %s status is %s, waiting for Stopped", serviceId, status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, model service[%s], reason[%s]\n", logId, request.GetAction(), serviceId, err.Error())
	}

	return
}

// DescribePresetImageList returns the full preset image list. The request
// carries Offset/Limit, so the pagination loop is built into this method: a
// unique-filter query terminates after the first round, a data-source query
// keeps paging until the full set is fetched. The API's TotalCount is an
// internal paging detail and never part of the return value.
func (me *TioneService) DescribePresetImageList(ctx context.Context, request *tionev20211111.DescribePresetImageListRequest) (presetImageList []*tionev20211111.PresetImageInfo, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribePresetImageListResponse
		offset   = uint64(0)
		limit    = uint64(100)
	)

	presetImageList = make([]*tionev20211111.PresetImageInfo, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTioneV20211111Client().DescribePresetImageList(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe preset image list failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe preset image list failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.PresetImageList) < 1 {
			break
		}

		presetImageList = append(presetImageList, response.Response.PresetImageList...)

		if uint64(len(response.Response.PresetImageList)) < limit {
			break
		}

		offset += limit
	}

	return
}

// DescribeTrainingTasks returns the full training task list. The request
// carries Offset/Limit, so the pagination loop is built into this method: a
// unique-filter query terminates after the first round, a data-source query
// keeps paging until the full set is fetched. The API's TotalCount is an
// internal paging detail and never part of the return value.
func (me *TioneService) DescribeTrainingTasks(ctx context.Context, request *tionev20211111.DescribeTrainingTasksRequest) (trainingTaskSet []*tionev20211111.TrainingTaskSetItem, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeTrainingTasksResponse
		offset   = uint64(0)
		limit    = uint64(50)
	)

	trainingTaskSet = make([]*tionev20211111.TrainingTaskSetItem, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTioneV20211111Client().DescribeTrainingTasks(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe training tasks failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe training tasks failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.TrainingTaskSet) < 1 {
			break
		}

		trainingTaskSet = append(trainingTaskSet, response.Response.TrainingTaskSet...)

		if uint64(len(response.Response.TrainingTaskSet)) < limit {
			break
		}

		offset += limit
	}

	return
}

// DescribeNotebooks returns the full notebook list. The request carries
// Offset/Limit, so the pagination loop is built into this method: a
// unique-filter query terminates after the first round, a data-source query
// keeps paging until the full set is fetched. The API's TotalCount is an
// internal paging detail and never part of the return value.
func (me *TioneService) DescribeNotebooks(ctx context.Context, request *tionev20211111.DescribeNotebooksRequest) (notebookSet []*tionev20211111.NotebookSetItem, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeNotebooksResponse
		offset   = int64(0)
		limit    = int64(100)
	)

	notebookSet = make([]*tionev20211111.NotebookSetItem, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTioneV20211111Client().DescribeNotebooks(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe notebooks failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe notebooks failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.NotebookSet) < 1 {
			break
		}

		notebookSet = append(notebookSet, response.Response.NotebookSet...)

		if int64(len(response.Response.NotebookSet)) < limit {
			break
		}

		offset += limit
	}

	return
}

// CreateExport creates a log export task and returns its export id. The API
// is asynchronous; the caller waits for the export status to reach a terminal
// state via WaitTioneExportResult.
func (me *TioneService) CreateExport(ctx context.Context, request *tionev20211111.CreateExportRequest) (exportId string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.CreateExportResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().CreateExport(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create tione export failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create tione export failed, reason:%+v", logId, err)
		return
	}

	if response.Response.ExportId == nil || *response.Response.ExportId == "" {
		err = fmt.Errorf("api %s returns empty export id", request.GetAction())
		return
	}

	exportId = *response.Response.ExportId

	return
}

// DescribeExport returns the export task identified by the request. The API
// is a single-item query, so a response without an export id is the
// structural "not found" signal (fwHelper.ErrNotFound).
func (me *TioneService) DescribeExport(ctx context.Context, request *tionev20211111.DescribeExportRequest) (export *tionev20211111.DescribeExportResponseParams, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeExportResponse
	)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().DescribeExport(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe tione export failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe tione export failed, reason:%+v", logId, err)
		return
	}

	if response.Response.ExportId == nil || *response.Response.ExportId == "" {
		return nil, fwHelper.ErrNotFound
	}

	export = response.Response

	return
}

// DeleteExport deletes a log export task (synchronous API).
func (me *TioneService) DeleteExport(ctx context.Context, request *tionev20211111.DeleteExportRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().DeleteExport(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete tione export failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete tione export failed, reason:%+v", logId, err)
	}

	return
}

// WaitTioneExportResult polls DescribeExport until the export task reaches a
// terminal status ("Completed" on success, "Failed"/"Expired" on failure).
// The export API is asynchronous without a task id, so the export id itself
// is the polling key.
func (me *TioneService) WaitTioneExportResult(ctx context.Context, exportId, tiProjectId string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tionev20211111.NewDescribeExportRequest()
	)
	request.ExportId = fwHelper.String(exportId)
	if tiProjectId != "" {
		request.TiProjectId = fwHelper.String(tiProjectId)
	}

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTioneV20211111Client().DescribeExport(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe tione export failed, Response is nil."))
		}

		switch fwHelper.StringOrEmpty(response.Response.Status) {
		case "Completed":
			return nil
		case "Failed", "Expired":
			return resource.NonRetryableError(fmt.Errorf("tione export %s failed with status %s", exportId, fwHelper.StringOrEmpty(response.Response.Status)))
		default:
			return resource.RetryableError(fmt.Errorf("tione export %s status is %s, waiting for Completed", exportId, fwHelper.StringOrEmpty(response.Response.Status)))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, export[%s], reason[%s]\n", logId, request.GetAction(), exportId, err.Error())
	}

	return
}

// DescribeLogs returns the log list. When the caller sets a positive Limit the
// query is user-driven paging: one request is sent with the caller's
// Offset/Limit and only that page is returned. Otherwise the method pages
// internally with the default page size 100, starting at the caller's Offset,
// until the full set is fetched.
func (me *TioneService) DescribeLogs(ctx context.Context, request *tionev20211111.DescribeLogsRequest) (content []*tionev20211111.LogIdentity, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeLogsResponse
		offset   = uint64(0)
		limit    = uint64(100)
	)

	if request.Offset != nil && *request.Offset > 0 {
		offset = *request.Offset
	}

	content = make([]*tionev20211111.LogIdentity, 0)

	singlePage := request.Limit != nil && *request.Limit > 0
	if singlePage {
		limit = *request.Limit
	}

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTioneV20211111Client().DescribeLogs(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe logs failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe logs failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.Content) < 1 {
			break
		}

		content = append(content, response.Response.Content...)

		if singlePage || uint64(len(response.Response.Content)) < limit {
			break
		}

		offset += limit
	}

	return
}

// DescribeBillingResourceGroup returns the node list of a billing resource
// group. The method pages internally with the fixed page size 100 and returns
// the full set plus the resource group management type from the last response;
// the total count stays an implementation detail of the paging loop.
func (me *TioneService) DescribeBillingResourceGroup(ctx context.Context, request *tionev20211111.DescribeBillingResourceGroupRequest) (instanceSet []*tionev20211111.Instance, resourceGroupSWType *string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeBillingResourceGroupResponse
		offset   = uint64(0)
		limit    = uint64(100)
	)

	instanceSet = make([]*tionev20211111.Instance, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTioneV20211111Client().DescribeBillingResourceGroup(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe billing resource group failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe billing resource group failed, reason:%+v", logId, errRet)
			return nil, nil, errRet
		}

		if len(response.Response.InstanceSet) < 1 {
			break
		}

		instanceSet = append(instanceSet, response.Response.InstanceSet...)

		if uint64(len(response.Response.InstanceSet)) < limit {
			break
		}

		offset += limit
	}

	resourceGroupSWType = response.Response.ResourceGroupSWType

	return
}

// DescribeEvents returns the full event list. The request carries
// Offset/Limit, so the pagination loop is built into this method: a
// unique-filter query terminates after the first round, a data-source query
// keeps paging until the full set is fetched. The API's TotalCount is an
// internal paging detail and never part of the return value.
func (me *TioneService) DescribeEvents(ctx context.Context, request *tionev20211111.DescribeEventsRequest) (events []*tionev20211111.Event, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeEventsResponse
		offset   = uint64(0)
		limit    = uint64(100)
	)

	events = make([]*tionev20211111.Event, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTioneV20211111Client().DescribeEvents(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe events failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe events failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.Events) < 1 {
			break
		}

		events = append(events, response.Response.Events...)

		if uint64(len(response.Response.Events)) < limit {
			break
		}

		offset += limit
	}

	return
}

// DescribeBillingResourceGroups returns the full billing resource group list.
// The request carries Offset/Limit, so the pagination loop is built into this
// method: a unique-filter query terminates after the first round, a
// data-source query keeps paging until the full set is fetched. The API's
// TotalCount is an internal paging detail and never part of the return value.
func (me *TioneService) DescribeBillingResourceGroups(ctx context.Context, request *tionev20211111.DescribeBillingResourceGroupsRequest) (resourceGroupSet []*tionev20211111.ResourceGroup, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeBillingResourceGroupsResponse
		offset   = int64(0)
		limit    = int64(100)
	)

	resourceGroupSet = make([]*tionev20211111.ResourceGroup, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTioneV20211111Client().DescribeBillingResourceGroups(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe billing resource groups failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe billing resource groups failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.ResourceGroupSet) < 1 {
			break
		}

		resourceGroupSet = append(resourceGroupSet, response.Response.ResourceGroupSet...)

		if int64(len(response.Response.ResourceGroupSet)) < limit {
			break
		}

		offset += limit
	}

	return
}

// DescribeBillingResourceGroupAttachedWorkspaces returns the workspaces
// attached to a billing resource group. The request has no paging fields, so
// the whole list is returned in a single call.
func (me *TioneService) DescribeBillingResourceGroupAttachedWorkspaces(ctx context.Context, request *tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesRequest) (workspaces []*tionev20211111.ResourceGroupAttachedWorkspace, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponse
	)

	errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().DescribeBillingResourceGroupAttachedWorkspaces(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe billing resource group attached workspaces failed, Response is nil."))
		}

		response = result
		return nil
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s describe billing resource group attached workspaces failed, reason:%+v", logId, errRet)
		return nil, errRet
	}

	workspaces = response.Response.Workspaces
	if workspaces == nil {
		workspaces = make([]*tionev20211111.ResourceGroupAttachedWorkspace, 0)
	}

	return
}

// CreateTrainingTask calls the CreateTrainingTask write API and returns the
// new training task id. The API is asynchronous but its response carries no
// task id — the caller polls the task instance status through
// DescribeTrainingTask (WaitTioneTrainingTaskCreateResult).
func (me *TioneService) CreateTrainingTask(ctx context.Context, request *tionev20211111.CreateTrainingTaskRequest) (trainingTaskId string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.CreateTrainingTaskResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().CreateTrainingTask(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create training task failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create training task failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Id == nil {
		err = fmt.Errorf("api %s returns empty training task id", request.GetAction())
		return
	}

	trainingTaskId = *response.Response.Id

	return
}

// DescribeTrainingTask calls the DescribeTrainingTask read API. It is an
// EXACT lookup: it returns the single TrainingTaskDetail of the requested
// id, so a nil detail means the task no longer exists (structural
// not-found; no error-code special casing).
func (me *TioneService) DescribeTrainingTask(ctx context.Context, request *tionev20211111.DescribeTrainingTaskRequest) (trainingTaskDetail *tionev20211111.TrainingTaskDetail, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeTrainingTaskResponse
	)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().DescribeTrainingTask(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe training task failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe training task failed, reason:%+v", logId, err)
		return nil, err
	}

	return response.Response.TrainingTaskDetail, nil
}

// DeleteTrainingTask calls the DeleteTrainingTask write API. The API is
// synchronous (no async_info), so no wait follows.
func (me *TioneService) DeleteTrainingTask(ctx context.Context, request *tionev20211111.DeleteTrainingTaskRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().DeleteTrainingTask(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete training task failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete training task failed, reason:%+v", logId, err)
	}

	return
}

// WaitTioneTrainingTaskCreateResult is the INSTANCE-STATUS wait shape: the
// async_info polling API (DescribeTrainingTask) takes the RESOURCE id, and
// the create response carries no task id at all. The wait polls the task
// status until the creation is settled.
// TODO(human): confirm the terminal status set with the product team.
// Creation is treated as done once the task reaches RUNNING / SUCCEED /
// STOPPED and failed on FAILED / SUBMIT_FAILED; a stop issued during
// creation (STOPPING) keeps waiting until it settles to STOPPED.
func (me *TioneService) WaitTioneTrainingTaskCreateResult(ctx context.Context, trainingTaskId string, tiProjectId string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tionev20211111.NewDescribeTrainingTaskRequest()
	)

	request.Id = fwHelper.String(trainingTaskId)
	if tiProjectId != "" {
		request.TiProjectId = fwHelper.String(tiProjectId)
	}

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTioneV20211111Client().DescribeTrainingTask(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil || response.Response.TrainingTaskDetail == nil {
			return resource.NonRetryableError(fmt.Errorf("describe training task failed, TrainingTaskDetail is nil."))
		}

		detail := response.Response.TrainingTaskDetail
		if detail.Status == nil {
			return resource.NonRetryableError(fmt.Errorf("describe training task %s returns empty status", trainingTaskId))
		}

		switch *detail.Status {
		case "RUNNING", "SUCCEED", "STOPPED":
			return nil
		case "FAILED", "SUBMIT_FAILED":
			return resource.NonRetryableError(fmt.Errorf("training task %s status is %s", trainingTaskId, *detail.Status))
		default:
			return resource.RetryableError(fmt.Errorf("training task %s status is %s", trainingTaskId, *detail.Status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, training task[%s], reason[%s]\n", logId, request.GetAction(), trainingTaskId, err.Error())
	}

	return
}

// Notebook terminal statuses reported by DescribeNotebook / DescribeNotebooks
// (vendored SDK filter documentation): Starting / Running / Stopped /
// Stopping / Failed / SubmitFailed.
const (
	// TioneNotebookStatusRunning is the status of a started notebook.
	TioneNotebookStatusRunning = "Running"
	// TioneNotebookStatusStopped is the status of a stopped notebook.
	TioneNotebookStatusStopped = "Stopped"
)

// tioneNotebookFailedStatuses are the terminal failure statuses of a notebook;
// waiting on them must stop immediately.
var tioneNotebookFailedStatuses = map[string]struct{}{
	"Failed":        {},
	"SubmitFailed":  {},
	"CreateFailed":  {},
	"StartFailed":   {},
	"StopFailed":    {},
	"DeleteFailed":  {},
	"ArrearsStop":   {},
	"ResourceEmpty": {},
}

// tioneNotebookIsFailedStatus reports whether status is a terminal failure
// status of a notebook.
func tioneNotebookIsFailedStatus(status string) bool {
	_, ok := tioneNotebookFailedStatuses[status]

	return ok
}

// CreateNotebook creates a notebook and returns its id. The API is
// asynchronous and returns no task id; the caller polls DescribeNotebook
// until the notebook becomes readable via WaitTioneNotebookResult.
func (me *TioneService) CreateNotebook(ctx context.Context, request *tionev20211111.CreateNotebookRequest) (notebookId string, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.CreateNotebookResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().CreateNotebook(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create notebook failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create notebook failed, reason:%+v", logId, err)
		return
	}

	if response.Response.Id == nil || *response.Response.Id == "" {
		err = fmt.Errorf("api %s returns empty notebook id", request.GetAction())
		return
	}

	notebookId = *response.Response.Id

	return
}

// DescribeNotebook queries one notebook by its id and returns its detail. A
// missing notebook yields the shared fwHelper.ErrNotFound sentinel.
func (me *TioneService) DescribeNotebook(ctx context.Context, request *tionev20211111.DescribeNotebookRequest) (notebook *tionev20211111.NotebookDetail, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeNotebookResponse
	)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().DescribeNotebook(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe notebook failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe notebook failed, reason:%+v", logId, err)
		return
	}

	if response.Response.NotebookDetail == nil || response.Response.NotebookDetail.Id == nil {
		return nil, fwHelper.ErrNotFound
	}

	notebook = response.Response.NotebookDetail

	return
}

// DeleteNotebook deletes a notebook. The API is asynchronous and returns no
// task id; the caller waits until the notebook is gone via
// WaitTioneNotebookDestroyed.
func (me *TioneService) DeleteNotebook(ctx context.Context, request *tionev20211111.DeleteNotebookRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().DeleteNotebook(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete notebook failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete notebook failed, reason:%+v", logId, err)
	}

	return
}

// StartNotebook starts a notebook. The API is asynchronous and returns no task
// id; the caller waits for the Running status via WaitTioneNotebookResult.
func (me *TioneService) StartNotebook(ctx context.Context, request *tionev20211111.StartNotebookRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().StartNotebook(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("start notebook failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s start notebook failed, reason:%+v", logId, err)
	}

	return
}

// StopNotebook stops a notebook. The API is asynchronous and returns no task
// id; the caller waits for the Stopped status via WaitTioneNotebookResult.
func (me *TioneService) StopNotebook(ctx context.Context, request *tionev20211111.StopNotebookRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().StopNotebook(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("stop notebook failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s stop notebook failed, reason:%+v", logId, err)
	}

	return
}

// ModifyNotebook modifies a notebook. The API is asynchronous and returns no
// task id; the caller waits until the notebook leaves the transient status
// via WaitTioneNotebookResult.
func (me *TioneService) ModifyNotebook(ctx context.Context, request *tionev20211111.ModifyNotebookRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().ModifyNotebook(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify notebook failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify notebook failed, reason:%+v", logId, err)
	}

	return
}

// ModifyNotebookTags replaces the tags of a notebook. The API is synchronous.
func (me *TioneService) ModifyNotebookTags(ctx context.Context, request *tionev20211111.ModifyNotebookTagsRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().ModifyNotebookTags(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify notebook tags failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify notebook tags failed, reason:%+v", logId, err)
	}

	return
}

// WaitTioneNotebookResult polls DescribeNotebook (the polling API of the
// asynchronous CreateNotebook / StartNotebook / StopNotebook / ModifyNotebook
// calls) until the notebook reaches one of the expected statuses. A terminal
// failure status stops the wait immediately.
func (me *TioneService) WaitTioneNotebookResult(ctx context.Context, notebookId, tiProjectId string, expectedStatuses []string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tionev20211111.NewDescribeNotebookRequest()
	)

	request.Id = fwHelper.String(notebookId)
	if tiProjectId != "" {
		request.TiProjectId = fwHelper.String(tiProjectId)
	}

	expected := make(map[string]struct{}, len(expectedStatuses))
	for _, status := range expectedStatuses {
		expected[status] = struct{}{}
	}

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTioneV20211111Client().DescribeNotebook(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe notebook failed, Response is nil."))
		}

		if response.Response.NotebookDetail == nil || response.Response.NotebookDetail.Id == nil {
			return resource.NonRetryableError(fmt.Errorf("notebook %s not found while waiting", notebookId))
		}

		status := fwHelper.StringOrEmpty(response.Response.NotebookDetail.Status)
		if _, ok := expected[status]; ok {
			return nil
		}

		if tioneNotebookIsFailedStatus(status) {
			return resource.NonRetryableError(fmt.Errorf("notebook %s failed with status %s", notebookId, status))
		}

		return resource.RetryableError(fmt.Errorf("notebook %s status is %s, waiting for %v", notebookId, status, expectedStatuses))
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, notebook[%s], reason[%s]\n", logId, request.GetAction(), notebookId, err.Error())
	}

	return
}

// WaitTioneNotebookDestroyed polls DescribeNotebook until the notebook no
// longer exists (destroy completed). The service-level fwHelper.ErrNotFound
// sentinel never surfaces here: a response without NotebookDetail IS the
// not-found terminal state and is judged explicitly.
func (me *TioneService) WaitTioneNotebookDestroyed(ctx context.Context, notebookId, tiProjectId string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tionev20211111.NewDescribeNotebookRequest()
	)

	request.Id = fwHelper.String(notebookId)
	if tiProjectId != "" {
		request.TiProjectId = fwHelper.String(tiProjectId)
	}

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTioneV20211111Client().DescribeNotebook(request)
		if e != nil {
			// A deleted notebook makes DescribeNotebook answer ResourceNotFound:
			// that IS the terminal "destroyed" state, not a failure.
			if fwHelper.IsSDKErrorCode(e, "ResourceNotFound") {
				return nil
			}

			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe notebook failed, Response is nil."))
		}

		if response.Response.NotebookDetail == nil || response.Response.NotebookDetail.Id == nil {
			return nil
		}

		status := fwHelper.StringOrEmpty(response.Response.NotebookDetail.Status)
		if tioneNotebookIsFailedStatus(status) {
			return resource.NonRetryableError(fmt.Errorf("notebook %s failed with status %s while waiting for deletion", notebookId, status))
		}

		return resource.RetryableError(fmt.Errorf("notebook %s still exists with status %s, waiting for destroyed", notebookId, status))
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, notebook[%s], reason[%s]\n", logId, request.GetAction(), notebookId, err.Error())
	}

	return
}

// StopTrainingTask calls the StopTrainingTask write API. The API is
// asynchronous and its response carries no task id: the caller polls the
// training task instance status through DescribeTrainingTask
// (WaitTioneTrainingTaskStoppedResult).
func (me *TioneService) StopTrainingTask(ctx context.Context, request *tionev20211111.StopTrainingTaskRequest) (err error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().StopTrainingTask(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("stop training task failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s stop training task failed, reason:%+v", logId, err)
	}

	return
}

// WaitTioneTrainingTaskStoppedResult is the INSTANCE-STATUS wait shape: the
// async_info polling API (DescribeTrainingTask) takes the RESOURCE id, and the
// StopTrainingTask response carries no task id at all. The wait polls the task
// status until the stop is settled.
// The vendored SDK documents the task status values as SUBMITTING / PENDING /
// STARTING / RUNNING / STOPPING / STOPPED / SUCCEED / FAILED / SUBMIT_FAILED:
// STOPPED and SUCCEED are the settled terminal states, FAILED and
// SUBMIT_FAILED mean the task cannot be stopped any more and end the wait with
// an error, and every other status keeps polling.
func (me *TioneService) WaitTioneTrainingTaskStoppedResult(ctx context.Context, trainingTaskId string, tiProjectId string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tionev20211111.NewDescribeTrainingTaskRequest()
	)

	request.Id = fwHelper.String(trainingTaskId)
	if tiProjectId != "" {
		request.TiProjectId = fwHelper.String(tiProjectId)
	}

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTioneV20211111Client().DescribeTrainingTask(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil || response.Response.TrainingTaskDetail == nil {
			return resource.NonRetryableError(fmt.Errorf("describe training task failed, TrainingTaskDetail is nil."))
		}

		detail := response.Response.TrainingTaskDetail
		if detail.Status == nil {
			return resource.NonRetryableError(fmt.Errorf("describe training task %s returns empty status", trainingTaskId))
		}

		switch *detail.Status {
		case "STOPPED", "SUCCEED":
			return nil
		case "FAILED", "SUBMIT_FAILED":
			return resource.NonRetryableError(fmt.Errorf("training task %s status is %s", trainingTaskId, *detail.Status))
		default:
			return resource.RetryableError(fmt.Errorf("training task %s status is %s, waiting for STOPPED", trainingTaskId, *detail.Status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, training task[%s], reason[%s]\n", logId, request.GetAction(), trainingTaskId, err.Error())
	}

	return
}
