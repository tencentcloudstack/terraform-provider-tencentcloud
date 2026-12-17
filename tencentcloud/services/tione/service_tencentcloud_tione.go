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

// DescribeNotebook returns the notebook detail addressed by the request's
// Id. It is the singleton describe shape: a response without a
// NotebookDetail object is the "confirmed absent" signal and returns the
// shared fwHelper.ErrNotFound sentinel; the caller distinguishes it from
// transport errors with errors.Is.
func (me *TioneService) DescribeNotebook(ctx context.Context, request *tionev20211111.DescribeNotebookRequest) (notebookDetail *tionev20211111.NotebookDetail, err error) {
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
		return nil, err
	}

	if response.Response.NotebookDetail == nil {
		return nil, fwHelper.ErrNotFound
	}

	return response.Response.NotebookDetail, nil
}

// StartNotebook performs the retried StartNotebook write call. The API is
// asynchronous but its response carries no task id, so the caller follows up
// with WaitNotebookRunning, which polls DescribeNotebook by the notebook id
// (instance-status wait shape).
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

// WaitNotebookRunning polls DescribeNotebook until the notebook reaches the
// Running status (instance-status wait shape: StartNotebook returns no task
// id, the notebook itself is polled by its id). The terminal failure
// statuses are Failed and SubmitFailed; every other non-terminal status
// keeps polling until the caller's timeout expires.
func (me *TioneService) WaitNotebookRunning(ctx context.Context, notebookId string, tiProjectId string, timeout time.Duration) (err error) {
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
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe notebook failed, Response is nil."))
		}

		if response.Response.NotebookDetail == nil {
			return resource.NonRetryableError(fmt.Errorf("notebook %s not found while waiting for it to start", notebookId))
		}

		if response.Response.NotebookDetail.Status == nil {
			return resource.NonRetryableError(fmt.Errorf("notebook %s returns empty status", notebookId))
		}

		switch *response.Response.NotebookDetail.Status {
		case "Running":
			return nil
		case "Failed", "SubmitFailed":
			return resource.NonRetryableError(fmt.Errorf("notebook %s failed to start, status is %s", notebookId, *response.Response.NotebookDetail.Status))
		default:
			return resource.RetryableError(fmt.Errorf("notebook %s status is %s, waiting for Running", notebookId, *response.Response.NotebookDetail.Status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, notebook[%s], reason[%s]\n", logId, request.GetAction(), notebookId, err.Error())
	}

	return
}
