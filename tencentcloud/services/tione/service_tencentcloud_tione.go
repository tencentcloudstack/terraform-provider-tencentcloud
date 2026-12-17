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

// CreateExport creates a log export (download) task and returns the new
// export id. The API is asynchronous (the export file is generated in the
// background), but its response carries no task id: completion is polled by
// the export id through DescribeExport (WaitExportCompleted below).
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
			return resource.NonRetryableError(fmt.Errorf("create export failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create export failed, reason:%+v", logId, err)
		return
	}

	if response.Response.ExportId == nil {
		err = fmt.Errorf("api %s returns empty export id", request.GetAction())
		return
	}

	exportId = *response.Response.ExportId

	return
}

// DescribeExport queries a single log export task by its export id. The API
// is an exact lookup, so the response item is returned as-is; an empty
// ExportId in the answer is the structural "not found" signal judged by the
// caller.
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
			return resource.NonRetryableError(fmt.Errorf("describe export failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe export failed, reason:%+v", logId, err)
		return nil, err
	}

	export = response.Response

	return
}

// DeleteExport deletes a log export task by its export id.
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
			return resource.NonRetryableError(fmt.Errorf("delete export failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete export failed, reason:%+v", logId, err)
	}

	return
}

// WaitExportCompleted is the instance-status wait shape: the polling API
// (DescribeExport) takes the RESOURCE id, and the export status is polled
// until a terminal value. Completed is the success terminal state; Failed
// and Expired are the failure terminal states; Processing and Queuing keep
// polling. The export may not be visible right after CreateExport returns,
// so an empty answer is retried rather than treated as an error.
func (me *TioneService) WaitExportCompleted(ctx context.Context, exportId string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tionev20211111.NewDescribeExportRequest()
	)

	request.ExportId = &exportId
	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTioneV20211111Client().DescribeExport(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe export failed, Response is nil."))
		}

		if response.Response.ExportId == nil {
			return resource.RetryableError(fmt.Errorf("export %s is not visible yet", exportId))
		}

		if response.Response.Status == nil {
			return resource.NonRetryableError(fmt.Errorf("export %s returns empty status", exportId))
		}

		switch *response.Response.Status {
		case "Completed":
			return nil
		case "Failed", "Expired":
			return resource.NonRetryableError(fmt.Errorf("export %s status is %s", exportId, *response.Response.Status))
		default:
			return resource.RetryableError(fmt.Errorf("export %s status is %s", exportId, *response.Response.Status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, export[%s], reason[%s]\n", logId, request.GetAction(), exportId, err.Error())
	}

	return
}
