package tione

import (
	"context"
	"fmt"
	"log"
	"time"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

func NewTioneService(client *connectivity.TencentCloudClient) TioneService {
	return TioneService{client: client}
}

// TioneService wraps the versioned SDK client of the tione product: every API
// call lives here, with retry and logging.
type TioneService struct {
	client *connectivity.TencentCloudClient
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

// DescribeTrainingTask returns the detail of a single training task. The API
// addresses one task directly (no pagination fields in the request), so the
// method carries no paging loop; an empty detail object means the task does
// not exist, signalled with the shared fwHelper.ErrNotFound sentinel.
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

	if response.Response.TrainingTaskDetail == nil {
		return nil, fwHelper.ErrNotFound
	}

	return response.Response.TrainingTaskDetail, nil
}

// StartTrainingTask starts an existing training task. The API is
// asynchronous and its response carries no task id (only RequestId), so the
// caller follows up with WaitTrainingTaskStarted, which polls the task
// status until RUNNING.
func (me *TioneService) StartTrainingTask(ctx context.Context, request *tionev20211111.StartTrainingTaskRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTioneV20211111Client().StartTrainingTask(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("start training task failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s start training task failed, reason:%+v", logId, err)
	}

	return
}

// WaitTrainingTaskStarted is the INSTANCE-STATUS wait shape: the polling
// API (DescribeTrainingTask) addresses the training task by its resource id
// and the write response carries no task id. It polls until the task
// reaches the RUNNING status or a terminal failure status.
func (me *TioneService) WaitTrainingTaskStarted(ctx context.Context, trainingTaskId string, tiProjectId string, timeout time.Duration) (err error) {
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
			// Error codes get ZERO second-guessing: retry classification is
			// tccommon.RetryError's job (never hand-wrap in RetryableError).
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil || response.Response.TrainingTaskDetail == nil || response.Response.TrainingTaskDetail.Status == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeTrainingTask task %s returns empty status", trainingTaskId))
		}

		status := *response.Response.TrainingTaskDetail.Status
		switch status {
		case "RUNNING", "SUCCEED":
			// SUCCEED means the task ran to completion on its way through
			// RUNNING: the start is fulfilled.
			return nil
		case "FAILED", "SUBMIT_FAILED", "STOPPED":
			return resource.NonRetryableError(fmt.Errorf("training task %s reached terminal status %s while waiting for RUNNING", trainingTaskId, status))
		default:
			return resource.RetryableError(fmt.Errorf("training task %s status is %s, waiting for RUNNING", trainingTaskId, status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, task[%s], reason[%s]\n", logId, request.GetAction(), trainingTaskId, err.Error())
	}

	return
}

// StopTrainingTask stops a running training task. The API is asynchronous and
// its response carries no task id (only RequestId), so the caller follows up
// with WaitTrainingTaskStopped, which polls the task status until STOPPED.
func (me *TioneService) StopTrainingTask(ctx context.Context, request *tionev20211111.StopTrainingTaskRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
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

// WaitTrainingTaskStopped is the INSTANCE-STATUS wait shape of the stop
// direction: the polling API (DescribeTrainingTask) addresses the training
// task by its resource id and the write response carries no task id. It polls
// until the task reaches a not-running status (STOPPED, or one it reached on
// its own such as SUCCEED / FAILED / SUBMIT_FAILED).
func (me *TioneService) WaitTrainingTaskStopped(ctx context.Context, trainingTaskId string, tiProjectId string, timeout time.Duration) (err error) {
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

		if response == nil || response.Response == nil || response.Response.TrainingTaskDetail == nil || response.Response.TrainingTaskDetail.Status == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeTrainingTask task %s returns empty status", trainingTaskId))
		}

		status := *response.Response.TrainingTaskDetail.Status
		switch status {
		case "STOPPED", "SUCCEED", "FAILED", "SUBMIT_FAILED":
			return nil
		default:
			return resource.RetryableError(fmt.Errorf("training task %s status is %s, waiting for STOPPED", trainingTaskId, status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, task[%s], reason[%s]\n", logId, request.GetAction(), trainingTaskId, err.Error())
	}

	return
}
