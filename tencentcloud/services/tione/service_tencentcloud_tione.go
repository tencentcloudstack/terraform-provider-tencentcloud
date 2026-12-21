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

// CreateNotebook calls CreateNotebook and returns the created notebook id.
// The API is asynchronous: it returns the notebook id only (no task id), and
// the provisioning progress is polled through DescribeNotebook by
// WaitNotebookRunning (the instance-status wait shape).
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

// DescribeNotebook calls DescribeNotebook and returns the notebook detail.
// The response carries no pagination, so a single retried call is enough; a
// nil detail means the notebook does not exist (a structural not-found
// signal for the caller).
func (me *TioneService) DescribeNotebook(ctx context.Context, request *tionev20211111.DescribeNotebookRequest) (notebookDetail *tionev20211111.NotebookDetail, err error) {
	var (
		logId = tccommon.GetLogId(ctx)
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

		notebookDetail = result.Response.NotebookDetail
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe notebook failed, reason:%+v", logId, err)
		return nil, err
	}

	return
}

// ModifyNotebook calls ModifyNotebook. The API is synchronous (no task id
// is returned).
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

// DeleteNotebook calls DeleteNotebook. The API is synchronous (no task id
// is returned), so there is no wait after the call.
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

// WaitNotebookRunning polls DescribeNotebook (the polling API named by the
// async_info of CreateNotebook) until the notebook reaches the running
// status. The write API returns no task id, so this is the instance-status
// wait shape.
// TODO(human): the official documentation does not enumerate the notebook
// status values - only Running is treated as the success terminal and
// Failed/Abnormal as failure terminals, any other status keeps polling
// until the timeout; confirm the status set with the product team.
func (me *TioneService) WaitNotebookRunning(ctx context.Context, notebookId string, tiProjectId *string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tionev20211111.NewDescribeNotebookRequest()
	)

	request.Id = &notebookId
	request.TiProjectId = tiProjectId

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTioneV20211111Client().DescribeNotebook(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil || response.Response.NotebookDetail == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeNotebook notebook %s returns empty detail", notebookId))
		}

		if response.Response.NotebookDetail.Status == nil {
			return resource.RetryableError(fmt.Errorf("notebook %s returns empty status, waiting for running", notebookId))
		}

		status := *response.Response.NotebookDetail.Status
		switch status {
		case "Running":
			return nil
		case "Failed", "Abnormal":
			return resource.NonRetryableError(fmt.Errorf("notebook %s creation failed, status is %s", notebookId, status))
		default:
			return resource.RetryableError(fmt.Errorf("notebook %s status is %s, waiting for running", notebookId, status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, notebook[%s], reason[%s]\n", logId, request.GetAction(), notebookId, err.Error())
	}

	return
}
