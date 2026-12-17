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
