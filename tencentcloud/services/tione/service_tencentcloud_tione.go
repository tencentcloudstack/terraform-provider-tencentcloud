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
